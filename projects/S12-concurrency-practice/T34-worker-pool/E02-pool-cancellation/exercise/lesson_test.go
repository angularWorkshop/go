package main

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
	"time"
)

func TestFirstErrorAndNoLaterStart(t *testing.T) {
	want := errors.New("original")
	var calls atomic.Int32
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, err := Process(ctx, []int{1, 2, 3}, 1, func(context.Context, int) (int, error) { calls.Add(1); return 0, want })
	if !errors.Is(err, want) || calls.Load() != 1 {
		t.Fatal(err, calls.Load())
	}
}
func TestCancellationJoinsStartedTask(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	entered := make(chan struct{})
	exited := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := Process(ctx, []int{1, 2}, 1, func(ctx context.Context, v int) (int, error) {
			close(entered)
			<-ctx.Done()
			close(exited)
			return 0, ctx.Err()
		})
		done <- err
	}()
	select {
	case <-entered:
	case <-ctx.Done():
		t.Fatal("not started")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		select {
		case <-exited:
		default:
			t.Fatal("returned before worker exit")
		}
	case <-time.After(time.Second):
		t.Fatal("blocked producer or worker")
	}
}
func TestPreCancelledAndOrdering(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Process(ctx, []int{1}, 1, func(context.Context, int) (int, error) { t.Fatal("started"); return 0, nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	got, err := Process(context.Background(), []int{3, 2, 1}, 2, func(_ context.Context, n int) (int, error) { return n * 2, nil })
	if err != nil || !reflect.DeepEqual(got, []int{6, 4, 2}) {
		t.Fatal(got, err)
	}
}
func TestInvalidWorkers(t *testing.T) {
	_, err := Process(context.Background(), nil, 0, nil)
	if !errors.Is(err, ErrWorkers) {
		t.Fatal(err)
	}
}
