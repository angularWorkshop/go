package main

import (
	"sync"
	"testing"
)

func TestCounterArithmetic(t *testing.T) {
	c := &Counter{}
	c.Add(3)
	c.Add(-1)
	if c.Value() != 2 {
		t.Fatal(c.Value())
	}
}
func TestConcurrentCounter(t *testing.T) {
	c := &Counter{}
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 500; j++ {
				c.Add(1)
				_ = c.Value()
			}
		}()
	}
	wg.Wait()
	if got := c.Value(); got != 20000 {
		t.Fatal(got)
	}
}
func TestIndependentCounters(t *testing.T) {
	first, second := &Counter{}, &Counter{}
	first.Add(8)
	if first.Value() != 8 || second.Value() != 0 {
		t.Fatal("state shared between instances")
	}
}
