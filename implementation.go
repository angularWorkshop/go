package roombook

import (
	"context"
	"errors"
	"sync"
)

type ReservationStore struct {
	mu     sync.Mutex
	used   bool
	before func()
}

func NewReservationStore(before func()) *ReservationStore { return &ReservationStore{before: before} }
func (s *ReservationStore) Reserve() bool {
	if s.before != nil {
		s.before()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.used {
		return false
	}
	s.used = true
	return true
}

type Catalog struct {
	mu        sync.Mutex
	equipment []string
}

func NewCatalog() *Catalog { return &Catalog{equipment: []string{"screen"}} }
func (c *Catalog) Snapshot() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string{}, c.equipment...)
}

type Task func(context.Context, int) (int, error)

var ErrWorkers = errors.New("workers must be positive")

func Process(ctx context.Context, values []int, workers int, task Task) ([]int, error) {
	if workers <= 0 {
		return nil, ErrWorkers
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	type job struct{ index, value int }
	jobs := make(chan job)
	out := make([]int, len(values))
	var first error
	var once sync.Once
	var wg sync.WaitGroup
	for i := 0; i < min(workers, len(values)); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-child.Done():
					return
				case j, ok := <-jobs:
					if !ok {
						return
					}
					if child.Err() != nil {
						return
					}
					v, err := task(child, j.value)
					if err != nil {
						once.Do(func() { first = err; cancel() })
						return
					}
					out[j.index] = v
				}
			}
		}()
	}
dispatch:
	for i, v := range values {
		if child.Err() != nil {
			break
		}
		select {
		case <-child.Done():
			break dispatch
		case jobs <- job{i, v}:
		}
	}
	close(jobs)
	wg.Wait()
	if first != nil {
		return nil, first
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
