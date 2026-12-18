package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func slot() Booking {
	return Booking{RoomID: 1, UserID: 1, Start: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), End: time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)}
}
func TestConcurrentConflict(t *testing.T) {
	r := NewRepository()
	var ok atomic.Int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := r.Book(slot())
			if err == nil {
				ok.Add(1)
			} else if !errors.Is(err, ErrConflict) {
				t.Error(err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if ok.Load() != 1 || len(r.Snapshot()) != 1 {
		t.Fatal(ok.Load(), r.Snapshot())
	}
}
func TestAdjacencyRoomAndCancellation(t *testing.T) {
	r := NewRepository()
	a, err := r.Book(slot())
	if err != nil {
		t.Fatal(err)
	}
	b := slot()
	b.Start = b.End
	b.End = b.End.Add(time.Hour)
	if _, err = r.Book(b); err != nil {
		t.Fatal("adjacent", err)
	}
	b = slot()
	b.RoomID = 2
	if _, err = r.Book(b); err != nil {
		t.Fatal("other room", err)
	}
	if err = r.Cancel(a.ID); err != nil {
		t.Fatal(err)
	}
	if err = r.Cancel(a.ID); err != nil {
		t.Fatal("repeat cancel", err)
	}
	if _, err = r.Book(slot()); err != nil {
		t.Fatal("cancelled blocks", err)
	}
	snap := r.Snapshot()
	snap[0].Status = "broken"
	if r.Snapshot()[0].Status != "cancelled" {
		t.Fatal("alias")
	}
}
func TestInvalid(t *testing.T) {
	b := slot()
	b.End = b.Start
	if _, err := NewRepository().Book(b); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}

func TestRejectInvalidOwnership(t *testing.T) {
	for _, change := range []func(*Booking){func(b *Booking) { b.RoomID = 0 }, func(b *Booking) { b.UserID = -1 }, func(b *Booking) { b.End = b.Start.Add(-time.Minute) }} {
		r := NewRepository()
		b := slot()
		change(&b)
		if _, e := r.Book(b); !errors.Is(e, ErrInvalid) || len(r.Snapshot()) != 0 {
			t.Fatal("invalid booking changed state", e)
		}
	}
}
func TestUTCAndServerFields(t *testing.T) {
	r := NewRepository()
	b := slot()
	b.ID = 999
	b.Status = "cancelled"
	b.Start = b.Start.In(time.FixedZone("offset", 7200))
	got, e := r.Book(b)
	if e != nil || got.ID != 1 || got.Status != "active" || got.Start.Location() != time.UTC || got.End.Location() != time.UTC {
		t.Fatal(got, e)
	}
	if e := r.Cancel(404); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
}
