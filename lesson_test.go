package main

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCachedInitializationError(t *testing.T) {
	var n atomic.Int32
	want := errors.New("init")
	g, _ := NewGate(2, func() error { n.Add(1); return want })
	for i := 0; i < 3; i++ {
		if !errors.Is(g.Do(context.Background(), func(context.Context) error { t.Fatal("upstream after init failure"); return nil }), want) {
			t.Fatal("lost init error")
		}
	}
	if n.Load() != 1 {
		t.Fatal(n.Load())
	}
}
func TestLimitCancellationAndRelease(t *testing.T) {
	g, _ := NewGate(1, nil)
	entered := make(chan struct{})
	release := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = g.Do(context.Background(), func(context.Context) error { close(entered); <-release; return errors.New("upstream") })
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("no entry")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !errors.Is(g.Do(ctx, func(context.Context) error { t.Fatal("cancelled call ran"); return nil }), context.Canceled) {
		t.Fatal("missing cancel")
	}
	close(release)
	wg.Wait()
	if err := g.Do(context.Background(), func(context.Context) error { return nil }); err != nil {
		t.Fatal("permit leaked", err)
	}
}
func TestOnceConcurrent(t *testing.T) {
	var n atomic.Int32
	g, _ := NewGate(3, func() error { n.Add(1); return nil })
	var wg sync.WaitGroup
	for i := 0; i < 9; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := g.Do(context.Background(), func(context.Context) error { return nil }); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if n.Load() != 1 {
		t.Fatal(n.Load())
	}
}
func TestInvalidLimit(t *testing.T) {
	if _, err := NewGate(0, nil); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
}

func TestActualPermitBound(t *testing.T) {
	g, _ := NewGate(2, nil)
	entered := make(chan struct{}, 3)
	release := make(chan struct{})
	defer close(release)
	done := make(chan error, 3)
	for i := 0; i < 3; i++ {
		go func() {
			done <- g.Do(context.Background(), func(context.Context) error { entered <- struct{}{}; <-release; return nil })
		}()
	}
	for i := 0; i < 2; i++ {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("missing parallel entry")
		}
	}
	select {
	case <-entered:
		t.Fatal("permit bound exceeded")
	case <-time.After(100 * time.Millisecond):
	}
}
func TestWaitingCancellation(t *testing.T) {
	g, _ := NewGate(1, nil)
	entered, release := make(chan struct{}), make(chan struct{})
	defer close(release)
	go func() {
		_ = g.Do(context.Background(), func(context.Context) error { close(entered); <-release; return nil })
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("no holder")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- g.Do(ctx, func(context.Context) error { t.Error("cancelled waiter executed"); return nil })
	}()
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
	case <-time.After(time.Second):
		t.Fatal("waiter ignored cancellation")
	}
}
