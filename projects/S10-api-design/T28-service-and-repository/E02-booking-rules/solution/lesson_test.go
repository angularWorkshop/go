package main

import (
	"errors"
	"testing"
	"time"
)

func at(hour int) time.Time { return time.Date(2026, 12, 8, hour, 0, 0, 0, time.UTC) }
func TestAdjacentBookings(t *testing.T) {
	s := NewBookings()
	for _, h := range []int{10, 11} {
		if _, e := s.CreateBooking(1, 7, at(h), at(h+1)); e != nil {
			t.Fatal(e)
		}
	}
	if len(s.ListBookings(7)) != 2 {
		t.Fatal(s.Rows)
	}
}
func TestActiveOverlap(t *testing.T) {
	s := NewBookings()
	b, _ := s.CreateBooking(1, 7, at(10), at(12))
	for _, pair := range [][2]int{{10, 11}, {9, 11}, {11, 13}, {9, 13}} {
		if _, e := s.CreateBooking(1, 8, at(pair[0]), at(pair[1])); !errors.Is(e, ErrConflict) {
			t.Fatal(pair, e)
		}
	}
	if _, e := s.CreateBooking(2, 8, at(10), at(12)); e != nil {
		t.Fatal(e)
	}
	_, _ = s.CancelBooking(b.ID, 7)
	if _, e := s.CreateBooking(1, 8, at(10), at(12)); e != nil {
		t.Fatal(e)
	}
}
func TestCancelOwnershipAndIdempotence(t *testing.T) {
	s := NewBookings()
	b, _ := s.CreateBooking(1, 7, at(10), at(11))
	if _, e := s.CancelBooking(b.ID, 8); !errors.Is(e, ErrMissing) {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		c, e := s.CancelBooking(b.ID, 7)
		if e != nil || c.Status != "cancelled" {
			t.Fatal(c, e)
		}
	}
	if len(s.Rows) != 1 {
		t.Fatal(s.Rows)
	}
	if _, e := s.CreateBooking(1, 7, at(10), at(10)); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
}
