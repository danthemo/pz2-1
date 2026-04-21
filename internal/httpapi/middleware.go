package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"example.com/pz4-monitoring/internal/metrics"
)

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		srw := NewStatusResponseWriter(w)

		next.ServeHTTP(srw, r)

		duration := time.Since(start).Seconds()
		path := r.URL.Path

		metrics.HTTPRequestsTotal.WithLabelValues(r.Method, path).Inc()
		metrics.HTTPRequestDuration.WithLabelValues(r.Method, path).Observe(duration)

		if srw.StatusCode() >= http.StatusBadRequest {
			metrics.HTTPErrorsTotal.WithLabelValues(
				r.Method,
				path,
				strconv.Itoa(srw.StatusCode()),
			).Inc()
		}
	})
}
