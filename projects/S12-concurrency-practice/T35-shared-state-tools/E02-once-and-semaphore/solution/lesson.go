package main

import (
	"context"
	"errors"
	"sync"
)

var ErrLimit = errors.New("limit must be positive")

type Gate struct {
	slots   chan struct{}
	once    sync.Once
	init    func() error
	initErr error
}

func NewGate(limit int, init func() error) (*Gate, error) {
	if limit <= 0 {
		return nil, ErrLimit
	}
	return &Gate{slots: make(chan struct{}, limit), init: init}, nil
}
func (g *Gate) Do(ctx context.Context, call func(context.Context) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case g.slots <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	defer func() { <-g.slots }()
	if err := ctx.Err(); err != nil {
		return err
	}
	g.once.Do(func() {
		if g.init != nil {
			g.initErr = g.init()
		}
	})
	if g.initErr != nil {
		return g.initErr
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return call(ctx)
}
