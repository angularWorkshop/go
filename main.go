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

type RoomPatch struct {
	Capacity   *int
	PriceCents *int64
}

func cloneRoom(room Room) Room {
	if room.Equipment != nil {
		room.Equipment = append([]string{}, room.Equipment...)
	}
	return room
}

func ApplyPatch(room Room, patch RoomPatch) (Room, error) {
	result := cloneRoom(room)
	if patch.Capacity != nil && (*patch.Capacity < 1 || *patch.Capacity > 1000) {
		return result, errors.New("capacity out of range")
	}
	if patch.PriceCents != nil && (*patch.PriceCents < 0 || *patch.PriceCents > 10000000) {
		return result, errors.New("price out of range")
	}
	if patch.Capacity != nil {
		result.Capacity = *patch.Capacity
	}
	if patch.PriceCents != nil {
		result.PriceCents = *patch.PriceCents
	}
	return result, nil
}

func main() {
	r := Room{Capacity: 8, PriceCents: 199}
	zero := int64(0)
	out, e := ApplyPatch(r, RoomPatch{PriceCents: &zero})
	fmt.Println(r.PriceCents, out.PriceCents, out.Capacity, e)
}
