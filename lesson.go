package main

import (
	"context"
	"errors"
	"sync"
)

type Task func(context.Context, int) (int, error)

var ErrWorkers = errors.New("workers must be positive")

func Process(ctx context.Context, values []int, workers int, task Task) ([]int, error) {
	if workers <= 0 {
		return nil, ErrWorkers
	}
	type job struct{ index, value int }
	jobs := make(chan job)
	results := make([]int, len(values))
	var wg sync.WaitGroup
	var first error
	var once sync.Once
	for i := 0; i < min(workers, len(values)); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				v, err := task(ctx, j.value)
				if err != nil {
					once.Do(func() { first = err })
				}
				results[j.index] = v
			}
		}()
	}
	for i, v := range values {
		jobs <- job{i, v}
	}
	close(jobs)
	wg.Wait()
	if first != nil {
		return nil, first
	}
	return results, nil
}
