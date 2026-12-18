package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

type trackedRows struct {
	closed  bool
	n       int
	failure error
}

func (r *trackedRows) Next() bool   { r.n++; return r.n < 3 }
func (r *trackedRows) Err() error   { return r.failure }
func (r *trackedRows) Close() error { r.closed = true; return nil }
func TestRowsClosed(t *testing.T) {
	r := &trackedRows{}
	if Consume(context.Background(), r) != nil || !r.closed {
		t.Fatal("Rows leak")
	}
}
func TestContextPreserved(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := &trackedRows{}
	if !errors.Is(Consume(ctx, r), context.Canceled) || !r.closed || r.n != 0 {
		t.Fatal("lost cancellation or cleanup")
	}
}
func TestRowsError(t *testing.T) {
	sentinel := errors.New("driver failed")
	r := &trackedRows{failure: sentinel}
	if !errors.Is(Consume(context.Background(), r), sentinel) || !r.closed {
		t.Fatal("iteration error lost")
	}
}
func TestHalfOpenPeriod(t *testing.T) {
	from := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0)
	if !InPeriod(from, from, to) || InPeriod(to, from, to) || InPeriod(from.Add(-time.Nanosecond), from, to) || !InPeriod(to.Add(-time.Nanosecond), from, to) {
		t.Fatal("boundary")
	}
}
func TestAtomicClaim(t *testing.T) {
	c := Claims{slots: map[string]bool{}}
	start := make(chan struct{})
	results := make(chan bool, 32)
	for i := 0; i < 32; i++ {
		go func() { <-start; results <- c.Claim("cedar/10:00") }()
	}
	close(start)
	wins := 0
	for i := 0; i < 32; i++ {
		if <-results {
			wins++
		}
	}
	if wins != 1 {
		t.Fatal(wins)
	}
	var zero Claims
	if !zero.Claim("other") || zero.Claim("other") {
		t.Fatal("zero value or duplicate")
	}
}
