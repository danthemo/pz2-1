package httpapi

import (
	"log"
	"net/http"
	"time"
)

// LoggerMiddleware logs basic details of each incoming HTTP request and sets the instance ID header.
func LoggerMiddleware(next http.Handler, instanceID string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Instance-ID", instanceID)
		start := time.Now()
		srw := NewStatusResponseWriter(w)

		next.ServeHTTP(srw, r)

		duration := time.Since(start)
		log.Printf("[HTTP] [%s] %s - %s %s - Status: %d - Duration: %v",
			instanceID,
			r.RemoteAddr,
			r.Method,
			r.URL.String(),
			srw.StatusCode(),
			duration,
		)
	})
}
