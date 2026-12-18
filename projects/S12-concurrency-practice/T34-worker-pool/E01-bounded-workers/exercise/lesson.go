package main

import (
	"context"
	"errors"
)

type Task func(context.Context, int) (int, error)

var ErrWorkers = errors.New("workers must be positive")

func Process(ctx context.Context, values []int, workers int, task Task) ([]int, error) {
	return nil, nil
}
