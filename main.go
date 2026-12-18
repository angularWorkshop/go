package main

import (
	"context"
	"net/http"
)

func NewServer(address string, handler http.Handler) *http.Server {
	return &http.Server{Addr: address, Handler: handler}
}
func UpstreamContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func main() {}
