package main

import (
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

func NewCatalog() *Catalog          { return &Catalog{rooms: make(map[int64]Room)} }
func (c *Catalog) Put(room Room)    {}
func (c *Catalog) Snapshot() []Room { return nil }
func (c *Catalog) RecordRequest()   {}
func (c *Catalog) Requests() int64  { return 0 }
