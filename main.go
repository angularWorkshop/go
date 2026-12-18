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
	defer rows.Close()
	if err := ctx.Err(); err != nil {
		return err
	}
	for rows.Next() {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return rows.Err()
}
func InPeriod(at, from, to time.Time) bool { return !at.Before(from) && at.Before(to) }

type Claims struct {
	mu    sync.Mutex
	slots map[string]bool
}

func (c *Claims) Claim(slot string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.slots == nil {
		c.slots = map[string]bool{}
	}
	if c.slots[slot] {
		return false
	}
	c.slots[slot] = true
	return true
}
func main() {}
