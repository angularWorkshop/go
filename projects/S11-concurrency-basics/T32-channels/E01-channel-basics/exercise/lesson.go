package main

import (
	"sync"
)

func TwoResults(first, second func() int) []int {
	results := make(chan int)
	var group sync.WaitGroup
	for _, work := range []func() int{first, second} {
		group.Add(1)
		go func(work func() int) { defer group.Done(); results <- work() }(work)
	}
	out := []int{0, <-results, <-results}
	group.Wait()
	return out
}
