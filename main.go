package main

import (
	"context"
	"sync"
	"time"
)

type Rows interface {
	Next() bool
	Err() error
	Close() error
}

func Consume(ctx context.Context, rows Rows) error {
	for rows.Next() {
	}
	return nil
}
func InPeriod(at, from, to time.Time) bool { return !at.Before(from) && !at.After(to) }

type Claims struct {
	mu    sync.Mutex
	slots map[string]bool
}

func (c *Claims) Claim(slot string) bool {
	if c.slots[slot] {
		return false
	}
	c.slots[slot] = true
	return true
}
func main() {}
