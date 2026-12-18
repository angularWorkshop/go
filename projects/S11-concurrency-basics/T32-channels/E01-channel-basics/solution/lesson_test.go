package main

import (
	"slices"
	"sort"
	"testing"
	"time"
)

func runTwo(t *testing.T, first, second func() int) []int {
	t.Helper()
	done := make(chan []int, 1)
	go func() { done <- TwoResults(first, second) }()
	select {
	case out := <-done:
		return out
	case <-time.After(time.Second):
		t.Fatal("channel protocol did not finish")
		return nil
	}
}
func TestBothResults(t *testing.T) {
	got := runTwo(t, func() int { return 4 }, func() int { return 7 })
	sort.Ints(got)
	if !slices.Equal(got, []int{4, 7}) {
		t.Fatal(got)
	}
}
func TestZeroResultIsData(t *testing.T) {
	got := runTwo(t, func() int { return 0 }, func() int { return 8 })
	sort.Ints(got)
	if !slices.Equal(got, []int{0, 8}) {
		t.Fatal(got)
	}
}
func TestChannelDeadline(t *testing.T) {
	done := make(chan []int, 1)
	go func() { done <- TwoResults(func() int { return 10 }, func() int { return 20 }) }()
	select {
	case got := <-done:
		if len(got) != 2 {
			t.Fatal(got)
		}
	case <-time.After(time.Second):
		t.Fatal("send/receive protocol deadlocked")
	}
}
