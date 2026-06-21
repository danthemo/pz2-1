package main

import (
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
	"strings"
	"time"

	"example.com/pz9-cache/internal/data"
)

func main() {
	certFile := "cert.pem"
	keyFile := "key.pem"

	// 1. Load configuration from environment variables
	dbFile := os.Getenv("DB_PATH")
	if dbFile == "" {
		dbFile = "guestbook.db"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8443"
	}
	if !strings.HasPrefix(port, ":") {
		port = ":" + port
	}

	instanceID := os.Getenv("INSTANCE_ID")
	if instanceID == "" {
		instanceID = "local-instance"
	}

	// 2. Ensure TLS certificates exist or auto-generate them
	log.Println("Checking TLS certificates...")
	if err := ensureCertificates(certFile, keyFile); err != nil {
		log.Fatalf("Failed to ensure TLS certificates: %v", err)
	}

	// 3. Initialize SQLite Database Repo
	log.Printf("Starting instance %s. Connecting to SQLite database: %s...", instanceID, dbFile)
	repo, err := data.NewRepo(dbFile)
	if err != nil {
		log.Fatalf("Failed to initialize repository: %v", err)
	}
	defer repo.Close()

	// 4. Set up HTTP handlers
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
			log.Printf("[%s] Task created in DB: ID=%d, Title=%q", instanceID, task.ID, task.Title)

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
		json.NewEncoder(w).Encode(map[string]string{"status": "UP", "instance": instanceID})
	})

	// Kubernetes Liveness Probe Handler
	mux.HandleFunc("/live", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "UP", "instance": instanceID})
	})

	// Kubernetes Readiness Probe Handler
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		tasks, err := repo.GetTasks()
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"status": "DOWN", "error": err.Error()})
			return
		}
		_ = tasks
		json.NewEncoder(w).Encode(map[string]string{"status": "UP", "instance": instanceID})
	})

	// Wrap with logging middleware
	rootHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("[HTTP] [%s] Request received: %s %s from %s", instanceID, r.Method, r.URL.Path, r.RemoteAddr)
		mux.ServeHTTP(w, r)
		log.Printf("[HTTP] [%s] Request handled: %s %s in %v", instanceID, r.Method, r.URL.Path, time.Since(start))
	})

	// 5. Start HTTPS Server
	log.Printf("[%s] Server starting on HTTPS https://localhost%s", instanceID, port)
	if err := http.ListenAndServeTLS(port, certFile, keyFile, rootHandler); err != nil {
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
			Organization: []string{"University Practice PZ15"},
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
