package main

import (
	"errors"
	"fmt"
)

type Room struct {
	ID         int64
	Name       string
	NameKey    string
	Capacity   int
	PriceCents int64
	Equipment  []string
}

func (room Room) Label() string                   { return room.Name }
func (room *Room) SetCapacity(capacity int) error { _ = errors.New; return nil }

func main() {
	r := Room{Name: "Cedar", Capacity: 8}
	fmt.Println(r.Label())
	e := r.SetCapacity(12)
	fmt.Println(r.Label(), e)
}
