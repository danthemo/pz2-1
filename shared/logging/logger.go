package logging

import (
	"log"
	"net/http"
	"time"

	"tech-ip-sem2/shared/middleware"
)

type statusWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusWriter) WriteHeader(statusCode int) {
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func Middleware(serviceName string, logger *log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			startedAt := time.Now()
			sw := &statusWriter{
				ResponseWriter: w,
				statusCode:     http.StatusOK,
			}

			next.ServeHTTP(sw, r)

			logger.Printf(
				"service=%s method=%s path=%s status=%d duration=%s request_id=%s remote=%s",
				serviceName,
				r.Method,
				r.URL.Path,
				sw.statusCode,
				time.Since(startedAt).Round(time.Millisecond),
				middleware.GetRequestID(r.Context()),
				r.RemoteAddr,
			)
		})
	}
}
