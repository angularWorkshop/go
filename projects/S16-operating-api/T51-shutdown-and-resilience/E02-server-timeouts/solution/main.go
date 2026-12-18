package main

import (
	"context"
	"net/http"
	"time"
)

func NewServer(address string, handler http.Handler) *http.Server {
	return &http.Server{Addr: address, Handler: handler, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 8 * time.Second, IdleTimeout: 30 * time.Second}
}
func UpstreamContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, 1500*time.Millisecond)
}

func main() {}
