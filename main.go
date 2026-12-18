package main

import (
	"context"
	"net/http"
	"time"
)

type Pinger interface{ PingContext(context.Context) error }

func Health(db Pinger, timeout time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
}
func MetricRoute(path string) string { return path }

func main() {}

type Metrics interface {
	Observe(string, int, time.Duration)
}

func Measure(metrics Metrics, next http.Handler) http.Handler { return next }
