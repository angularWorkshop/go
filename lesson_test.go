package main

import (
	"slices"
	"testing"
	"time"
)

func TestProducerClosesAfterData(t *testing.T) {
	done := make(chan []int, 1)
	go func() { done <- Collect(Produce([]int{0, 4, 7})) }()
	select {
	case out := <-done:
		if !slices.Equal(out, []int{0, 4, 7}) {
			t.Fatal(out)
		}
	case <-time.After(time.Second):
		t.Fatal("range did not terminate")
	}
}
func TestEmptyProducerCloses(t *testing.T) {
	done := make(chan []int, 1)
	go func() { done <- Collect(Produce(nil)) }()
	select {
	case out := <-done:
		if len(out) != 0 {
			t.Fatal(out)
		}
	case <-time.After(time.Second):
		t.Fatal("empty producer did not close")
	}
}
func TestReceiveOK(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 0
	close(ch)
	value, ok := Receive(ch)
	if value != 0 || !ok {
		t.Fatal(value, ok)
	}
	value, ok = Receive(ch)
	if value != 0 || ok {
		t.Fatal(value, ok)
	}
}
