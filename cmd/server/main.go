package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"time"

	"example.com/pz9-cache/internal/data"
	"example.com/pz9-cache/internal/rabbitmq"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	certFile := "cert.pem"
	keyFile := "key.pem"
	dbFile := "guestbook.db"

	// 1. Ensure TLS certificates exist or auto-generate them
	log.Println("Checking TLS certificates...")
	if err := ensureCertificates(certFile, keyFile); err != nil {
		log.Fatalf("Failed to ensure TLS certificates: %v", err)
	}

	// 2. Initialize SQLite Database Repo
	log.Printf("Connecting to SQLite database: %s...", dbFile)
	repo, err := data.NewRepo(dbFile)
	if err != nil {
		log.Fatalf("Failed to initialize repository: %v", err)
	}
	defer repo.Close()

	// 3. Connect to RabbitMQ
	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@localhost:5672/"
	}
	log.Printf("Connecting to RabbitMQ at %s...", rabbitmqURL)
	conn, ch, err := rabbitmq.Connect(rabbitmqURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()
	defer ch.Close()

	// 4. Configure Dead Letter Exchange (DLX) & Dead Letter Queue (DLQ)
	err = ch.ExchangeDeclare(
		"tasks_dlx", // name
		"direct",    // type
		true,        // durable
		false,       // auto-deleted
		false,       // internal
		false,       // no-wait
		nil,         // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare DLX: %v", err)
	}

	_, err = ch.QueueDeclare(
		"tasks_dlq", // name
		true,        // durable
		false,       // delete when unused
		false,       // exclusive
		false,       // no-wait
		nil,         // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare DLQ: %v", err)
	}

	err = ch.QueueBind(
		"tasks_dlq", // queue name
		"tasks_dlq", // routing key
		"tasks_dlx", // exchange
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to bind DLQ to DLX: %v", err)
	}

	// Declare main queue with DLX arguments
	queueName := "tasks"
	args := amqp.Table{
		"x-dead-letter-exchange":    "tasks_dlx",
		"x-dead-letter-routing-key": "tasks_dlq",
	}
	_, err = ch.QueueDeclare(
		queueName, // name
		true,      // durable
		false,     // delete when unused
		false,     // exclusive
		false,     // no-wait
		args,      // arguments linking to DLX
	)
	if err != nil {
		log.Fatalf("Failed to declare a queue: %v", err)
	}
	log.Printf("Queues %q and %q successfully initialized.", queueName, "tasks_dlq")

	// 5. Set up HTTP handlers
	mux := http.NewServeMux()

	// Serve the static index.html UI
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "templates/index.html")
	})

	// Tasks API Handler
	mux.HandleFunc("/api/tasks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method {
		case http.MethodGet:
			tasks, err := repo.GetTasks()
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			json.NewEncoder(w).Encode(tasks)

		case http.MethodPost:
			var req struct {
				Title       string `json:"title"`
				Description string `json:"description"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request body"})
				return
			}

			if req.Title == "" {
				w.WriteHeader(http.StatusBadRequest)
				json.NewEncoder(w).Encode(map[string]string{"error": "Task title cannot be empty"})
				return
			}

			// Create in SQLite
			task, err := repo.CreateTask(req.Title, req.Description)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
				return
			}
			log.Printf("[Server] Task created in DB: ID=%d, Title=%q", task.ID, task.Title)

			// Publish to RabbitMQ
			taskBytes, err := json.Marshal(task)
			if err != nil {
				log.Printf("Warning: Failed to marshal task for publishing: %v", err)
			} else {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				err = ch.PublishWithContext(ctx,
					"",        // exchange
					queueName, // routing key / queue name
					false,     // mandatory
					false,     // immediate
					amqp.Publishing{
						ContentType:  "application/json",
						DeliveryMode: amqp.Persistent, // make message persistent
						Headers: amqp.Table{
							"x-retry-count": int32(0),
						},
						Body:         taskBytes,
					},
				)
				cancel()
				if err != nil {
					log.Printf("Error: Failed to publish task to RabbitMQ: %v", err)
				} else {
					log.Printf("[Server] Task published to RabbitMQ queue %q: ID=%d", queueName, task.ID)
				}
			}

			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(task)

		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
		}
	})

	// Health Check Handler
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "UP"})
	})

	// Wrap with logging middleware
	rootHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("[HTTP] Request received: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		mux.ServeHTTP(w, r)
		log.Printf("[HTTP] Request handled: %s %s in %v", r.Method, r.URL.Path, time.Since(start))
	})

	// 6. Start HTTPS Server
	addr := ":8443"
	log.Printf("Server starting on HTTPS https://localhost%s", addr)
	if err := http.ListenAndServeTLS(addr, certFile, keyFile, rootHandler); err != nil {
		log.Fatalf("Server failed to run: %v", err)
	}
}

// ensureCertificates checks if cert.pem and key.pem exist; if not, generates them.
func ensureCertificates(certPath, keyPath string) error {
	_, errCert := os.Stat(certPath)
	_, errKey := os.Stat(keyPath)

	if errCert == nil && errKey == nil {
		log.Println("TLS certificates already exist.")
		return nil
	}

	log.Println("Generating self-signed TLS certificates...")
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("failed to generate private key: %w", err)
	}

	notBefore := time.Now()
	notAfter := notBefore.Add(365 * 24 * time.Hour) // Valid for 1 year

	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		return fmt.Errorf("failed to generate serial number: %w", err)
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"University Practice PZ13"},
			CommonName:   "localhost",
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}

	template.IPAddresses = append(template.IPAddresses, net.ParseIP("127.0.0.1"))
	template.DNSNames = append(template.DNSNames, "localhost")

	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return fmt.Errorf("failed to create certificate: %w", err)
	}

	certOut, err := os.Create(certPath)
	if err != nil {
		return fmt.Errorf("failed to open cert.pem for writing: %w", err)
	}
	defer certOut.Close()
	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: derBytes}); err != nil {
		return fmt.Errorf("failed to write data to cert.pem: %w", err)
	}

	keyOut, err := os.OpenFile(keyPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("failed to open key.pem for writing: %w", err)
	}
	defer keyOut.Close()
	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return fmt.Errorf("failed to marshal private key: %w", err)
	}
	if err := pem.Encode(keyOut, &pem.Block{Type: "PRIVATE KEY", Bytes: privBytes}); err != nil {
		return fmt.Errorf("failed to write data to key.pem: %w", err)
	}

	log.Println("Self-signed TLS certificates successfully generated.")
	return nil
}
