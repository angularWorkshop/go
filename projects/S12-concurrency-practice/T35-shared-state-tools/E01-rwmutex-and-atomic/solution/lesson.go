package main

import (
	"sort"
	"sync"
	"sync/atomic"
)

type Room struct {
	ID         int64
	Name       string
	NameKey    string
	Capacity   int
	PriceCents int64
	Equipment  []string
}
type Catalog struct {
	mu       sync.RWMutex
	rooms    map[int64]Room
	requests atomic.Int64
}

func NewCatalog() *Catalog { return &Catalog{rooms: make(map[int64]Room)} }
func (c *Catalog) Put(room Room) {
	c.mu.Lock()
	defer c.mu.Unlock()
	room.Equipment = append([]string(nil), room.Equipment...)
	c.rooms[room.ID] = room
}
func (c *Catalog) Snapshot() []Room {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Room, 0, len(c.rooms))
	for _, r := range c.rooms {
		r.Equipment = append([]string(nil), r.Equipment...)
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
func (c *Catalog) RecordRequest()  { c.requests.Add(1) }
func (c *Catalog) Requests() int64 { return c.requests.Load() }
