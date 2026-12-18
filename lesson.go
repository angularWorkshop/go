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
	return &Gate{slots: make(chan struct{}, 1), init: init}, nil
}
func (g *Gate) Do(ctx context.Context, call func(context.Context) error) error { return nil }
