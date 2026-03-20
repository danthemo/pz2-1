package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"tech-ip-sem2/services/auth/internal/handlers"
	"tech-ip-sem2/services/auth/internal/service"
	"tech-ip-sem2/shared/logging"
	"tech-ip-sem2/shared/middleware"
)

func main() {
	port := getEnv("AUTH_PORT", "8081")

	logger := log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds)
	authService := service.New()
	authHandler := handlers.New(authService)

	mux := http.NewServeMux()
	authHandler.Register(mux)

	handler := middleware.RequestID(logging.Middleware("auth", logger)(mux))

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Printf("service=auth msg=\"starting auth service\" port=%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("service=auth msg=\"server stopped\" error=%v", err)
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
