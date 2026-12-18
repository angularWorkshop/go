package main

import (
	"context"
	"time"
)

func SendAfter(ctx context.Context, delay time.Duration, out chan<- int, value int) error {
	if e := ctx.Err(); e != nil {
		return e
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case out <- value + 1:
		return nil
	}
}
