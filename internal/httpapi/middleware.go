package httpapi

import (
	"log"
	"net/http"
	"time"
)

// LoggerMiddleware logs basic details of each incoming HTTP request.
func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		srw := NewStatusResponseWriter(w)

		next.ServeHTTP(srw, r)

		duration := time.Since(start)
		log.Printf("[HTTP] %s - %s %s - Status: %d - Duration: %v",
			r.RemoteAddr,
			r.Method,
			r.URL.String(),
			srw.StatusCode(),
			duration,
		)
	})
}
