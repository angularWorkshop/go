package main

import (
	"sync"
)

func Reports(jobs []func() int) []int {
	out := make([]int, len(jobs))
	var group sync.WaitGroup
	for i, job := range jobs {
		group.Add(1)
		go func(i int, job func() int) { defer group.Done(); out[i] = job() + 1 }(i, job)
	}
	group.Wait()
	return out
}
