package roombook

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestReservationAtomic(t *testing.T) {
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	s := NewReservationStore(func() { entered <- struct{}{}; <-release })
	done := make(chan bool, 2)
	for i := 0; i < 2; i++ {
		go func() { done <- s.Reserve() }()
	}
	for i := 0; i < 2; i++ {
		select {
		case <-entered:
		case <-time.After(time.Second):
			close(release)
			t.Fatal("got missing attempt want both attempts")
		}
	}
	close(release)
	wins := 0
	for i := 0; i < 2; i++ {
		select {
		case ok := <-done:
			if ok {
				wins++
			}
		case <-time.After(time.Second):
			t.Fatal("got unfinished attempt want completed")
		}
	}
	if wins != 1 {
		t.Fatalf("got %d winners want 1", wins)
	}
}
func TestQueueCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered, exited := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, e := Process(ctx, []int{1}, 1, func(ctx context.Context, _ int) (int, error) {
			close(entered)
			<-ctx.Done()
			close(exited)
			return 0, ctx.Err()
		})
		done <- e
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("got no task want started")
	}
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatalf("got %v want canceled", e)
		}
		select {
		case <-exited:
		default:
			t.Fatal("got early return want joined task")
		}
	case <-time.After(time.Second):
		t.Fatal("got blocked queue want cancellation")
	}
}
func TestSnapshotOwnership(t *testing.T) {
	c := NewCatalog()
	a := c.Snapshot()
	if len(a) != 1 {
		t.Fatalf("got %d items want 1", len(a))
	}
	a[0] = "changed"
	if got := c.Snapshot()[0]; got != "screen" {
		t.Fatalf("got %s want screen", got)
	}
}
