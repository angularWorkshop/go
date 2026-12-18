package main

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBoundAndOrder(t *testing.T) {
	var active, peak atomic.Int32
	entered := make(chan struct{}, 3)
	release := make(chan struct{})
	var once sync.Once
	task := func(ctx context.Context, v int) (int, error) {
		n := active.Add(1)
		for old := peak.Load(); n > old; old = peak.Load() {
			if peak.CompareAndSwap(old, n) {
				break
			}
		}
		entered <- struct{}{}
		select {
		case <-release:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
		active.Add(-1)
		return v * 2, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	done := make(chan struct{})
	var got []int
	var err error
	go func() { got, err = Process(ctx, []int{3, 1, 2}, 2, task); close(done) }()
	for i := 0; i < 2; i++ {
		select {
		case <-entered:
		case <-ctx.Done():
			once.Do(func() { close(release) })
			t.Fatal("workers did not start")
		}
	}
	select {
	case <-entered:
		once.Do(func() { close(release) })
		t.Fatal("a third task started while both worker slots were held")
	case <-time.After(100 * time.Millisecond):
	}
	once.Do(func() { close(release) })
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("pool did not finish")
	}
	if err != nil || !reflect.DeepEqual(got, []int{6, 2, 4}) || peak.Load() > 2 {
		t.Fatalf("got %v %v peak=%d", got, err, peak.Load())
	}
}
func TestInvalidWorkers(t *testing.T) {
	for _, n := range []int{0, -1} {
		_, err := Process(context.Background(), nil, n, func(context.Context, int) (int, error) { t.Fatal("called"); return 0, nil })
		if !errors.Is(err, ErrWorkers) {
			t.Fatal(err)
		}
	}
}
func TestEmptyAndFailure(t *testing.T) {
	got, err := Process(context.Background(), []int{}, 2, func(context.Context, int) (int, error) { return 0, nil })
	if err != nil || len(got) != 0 {
		t.Fatal(got, err)
	}
	want := errors.New("task")
	_, err = Process(context.Background(), []int{1}, 1, func(context.Context, int) (int, error) { return 0, want })
	if !errors.Is(err, want) {
		t.Fatal(err)
	}
}
