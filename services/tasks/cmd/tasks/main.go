package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"tech-ip-sem2/services/tasks/internal/client"
	"tech-ip-sem2/services/tasks/internal/handlers"
	"tech-ip-sem2/services/tasks/internal/service"
	"tech-ip-sem2/shared/httpx"
	"tech-ip-sem2/shared/logging"
	"tech-ip-sem2/shared/middleware"
)

func main() {
	port := getEnv("TASKS_PORT", "8082")
	authBaseURL := getEnv("AUTH_BASE_URL", "http://127.0.0.1:8081")
	authTimeout := getEnvAsDuration("AUTH_TIMEOUT_MS", 3000)

	logger := log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds)
	store := service.NewStore()
	httpClient := httpx.NewClient(authTimeout)
	authClient := client.New(authBaseURL, authTimeout, httpClient)
	taskHandler := handlers.New(store, authClient)

	mux := http.NewServeMux()
	taskHandler.Register(mux)

	handler := middleware.RequestID(logging.Middleware("tasks", logger)(mux))

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Printf(
		"service=tasks msg=\"starting tasks service\" port=%s auth_base_url=%s auth_timeout=%s",
		port,
		authBaseURL,
		authTimeout,
	)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("service=tasks msg=\"server stopped\" error=%v", err)
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func getEnvAsDuration(key string, fallbackMS int) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return time.Duration(fallbackMS) * time.Millisecond
	}

	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return time.Duration(fallbackMS) * time.Millisecond
	}

	return time.Duration(value) * time.Millisecond
}
