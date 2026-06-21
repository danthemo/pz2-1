package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"time"

	"example.com/pz9-cache/internal/data"
	"example.com/pz9-cache/internal/httpapi"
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

	// 2. Initialize SQLite Database Repo and Redis client
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	instanceID := os.Getenv("INSTANCE_ID")
	if instanceID == "" {
		instanceID = "local-instance"
	}
	log.Printf("Starting instance %s. Connecting to SQLite database: %s and Redis: %s...", instanceID, dbFile, redisAddr)
	repo, err := data.NewRepo(dbFile, redisAddr)
	if err != nil {
		log.Fatalf("Failed to initialize repository: %v", err)
	}
	defer repo.Close()

	// 3. Set up routes
	handler := httpapi.NewHandler(repo, instanceID)
	mux := http.NewServeMux()

	mux.HandleFunc("/", handler.IndexHandler)
	mux.HandleFunc("/login", handler.LoginHandler)
	mux.HandleFunc("/logout", handler.LogoutHandler)
	mux.HandleFunc("/comments/safe", handler.AddCommentSafeHandler)
	mux.HandleFunc("/comments/unsafe", handler.AddCommentUnsafeHandler)
	mux.HandleFunc("/comments/get", handler.GetCommentHandler)
	mux.HandleFunc("/comments/delete", handler.DeleteCommentHandler)
	mux.HandleFunc("/health", handler.Health)

	// 4. Wrap with Logger Middleware
	rootHandler := httpapi.LoggerMiddleware(mux, instanceID)

	// 5. Start HTTPS Server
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

	// If both exist, do nothing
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
			Organization: []string{"University Practice PZ6"},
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

	// Write certificate file
	certOut, err := os.Create(certPath)
	if err != nil {
		return fmt.Errorf("failed to open cert.pem for writing: %w", err)
	}
	defer certOut.Close()
	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: derBytes}); err != nil {
		return fmt.Errorf("failed to write data to cert.pem: %w", err)
	}

	// Write key file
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
