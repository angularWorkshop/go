package main

import (
	"sync"
)

func Produce(values []int) <-chan int {
	out := make(chan int)
	snapshot := append([]int(nil), values...)
	go func() {
		defer close(out)
		for _, v := range snapshot {
			out <- v
		}
	}()
	return out
}
func Collect(in <-chan int) []int {
	out := []int{}
	for value := range in {
		if value != 0 {
			out = append(out, value)
		}
	}
	return out
}
func Receive(in <-chan int) (int, bool) { value, ok := <-in; return value, ok }

var _ sync.WaitGroup
