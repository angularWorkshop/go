package main

import (
	"context"
	"errors"
	"sync"
	"time"
)

type Lifecycle struct {
	mu       sync.Mutex
	draining bool
	active   sync.WaitGroup
}

func (l *Lifecycle) Start() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.draining {
		return false
	}
	l.active.Add(1)
	return true
}
func (l *Lifecycle) Done() { l.active.Done() }
func (l *Lifecycle) BeginDrain() {
	l.mu.Lock()
	l.draining = true
	l.mu.Unlock()
}
func (l *Lifecycle) Shutdown(ctx context.Context) error {
	l.mu.Lock()
	l.draining = true
	l.mu.Unlock()
	done := make(chan struct{})
	go func() { l.active.Wait(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type HTTPServer interface {
	Shutdown(context.Context) error
	Close() error
}

// joinWorkers must join cooperative workers after cancellation, not start new work.
func Stop(parent context.Context, timeout time.Duration, l *Lifecycle, server HTTPServer, cancelWorkers, joinWorkers func(), closePool func() error) error {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	l.BeginDrain()
	cancelWorkers()
	err := server.Shutdown(ctx)
	if err != nil {
		err = errors.Join(err, server.Close())
	}
	drainErr := l.Shutdown(ctx)
	joinWorkers()
	if drainErr != nil {
		return errors.Join(err, drainErr)
	}
	return errors.Join(err, closePool())
}
func main() {}
