package main

import (
	"context"
	"sync"
	"time"
)

type Lifecycle struct {
	mu       sync.Mutex
	draining bool
	active   sync.WaitGroup
}

func (l *Lifecycle) Start() bool                        { l.active.Add(1); return true }
func (l *Lifecycle) Done()                              { l.active.Done() }
func (l *Lifecycle) Shutdown(ctx context.Context) error { return nil }

func main() {}

type HTTPServer interface {
	Shutdown(context.Context) error
	Close() error
}

func Stop(parent context.Context, timeout time.Duration, l *Lifecycle, server HTTPServer, cancelWorkers, joinWorkers func(), closePool func() error) error {
	server.Close()
	cancelWorkers()
	joinWorkers()
	return closePool()
}
