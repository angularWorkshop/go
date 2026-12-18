package main

import (
	"context"
	"net/http"
	"time"
)

type Pinger interface{ PingContext(context.Context) error }

func Health(db Pinger, timeout time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health/live" {
			w.WriteHeader(200)
			return
		}
		if r.URL.Path != "/health/ready" {
			http.NotFound(w, r)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		if db.PingContext(ctx) != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(200)
	})
}
func MetricRoute(path string) string {
	if path == "/api/v1/rooms" {
		return "/api/v1/rooms"
	}
	return "unmatched"
}

// Observe records one counter increment and one duration sample for a bounded label.
type Metrics interface {
	Observe(route string, status int, duration time.Duration)
}
type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) WriteHeader(code int) {
	if w.wrote {
		return
	}
	w.wrote = true
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}
func Measure(metrics Metrics, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		out := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(out, r)
		metrics.Observe(MetricRoute(r.URL.Path), out.status, time.Since(start))
	})
}
func main() {}
