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

func (room Room) Label() string { return fmt.Sprintf("%s: %d seats", room.Name, room.Capacity) }
func (room *Room) SetCapacity(capacity int) error {
	if room == nil {
		return errors.New("room is nil")
	}
	if capacity < 1 || capacity > 1000 {
		return errors.New("capacity out of range")
	}
	room.Capacity = capacity
	return nil
}

func main() {
	r := Room{Name: "Cedar", Capacity: 8}
	fmt.Println(r.Label())
	e := r.SetCapacity(12)
	fmt.Println(r.Label(), e)
}
