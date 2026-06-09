// Package httpserver
package httpserver

import (
	"net/http"
	"time"

	"payments-api/pkg/metrics"
)

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (w *responseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// helper: normalize path
func normalizePath(path string) string {
	switch {
	case len(path) >= 10 && path[:10] == "/payments/":
		return "/payments/:id"

	case len(path) >= 7 && path[:7] == "/users/":
		return "/users/:id"

	default:
		return path
	}
}

func MetricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		ww := &responseWriter{
			ResponseWriter: w,
			status:         200,
		}

		next.ServeHTTP(ww, r)

		duration := time.Since(start).Seconds()

		method := r.Method
		path := normalizePath(r.URL.Path)
		status := http.StatusText(ww.status)

		metrics.HTTPRequestsTotal.WithLabelValues(method, path, status).Inc()
		metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
	})
}
