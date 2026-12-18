package main

import (
	"slices"
	"testing"
	"time"
)

func TestEveryJobCompletes(t *testing.T) {
	jobs := []func() int{func() int { return 4 }, func() int { return 7 }, func() int { return -2 }}
	if out := Reports(jobs); !slices.Equal(out, []int{4, 7, -2}) {
		t.Fatal(out)
	}
	if out := Reports(nil); len(out) != 0 {
		t.Fatal(out)
	}
}
func TestNoEarlyReturn(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	defer close(release)
	done := make(chan []int, 1)
	go func() { done <- Reports([]func() int{func() int { close(entered); <-release; return 9 }}) }()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("job never started")
	}
	select {
	case <-done:
		t.Fatal("returned with unfinished job")
	default:
	}
}
func TestConcurrentScheduleIndependent(t *testing.T) {
	entered := make(chan struct{}, 2)
	release := make(chan struct{})
	done := make(chan []int, 1)
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	job := func() int { entered <- struct{}{}; <-release; return 8 }
	go func() { done <- Reports([]func() int{job, job}) }()
	for i := 0; i < 2; i++ {
		select {
		case <-entered:
		case <-time.After(time.Second):
			t.Fatal("jobs were not independently started")
		}
	}
	close(release)
	select {
	case out := <-done:
		if !slices.Equal(out, []int{8, 8}) {
			t.Fatal(out)
		}
	case <-time.After(time.Second):
		t.Fatal("join did not finish")
	}
}
