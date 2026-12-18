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

func ApplyPatch(room Room, patch RoomPatch) (Room, error) { _ = errors.New; return room, nil }

func main() {
	r := Room{Capacity: 8, PriceCents: 199}
	zero := int64(0)
	out, e := ApplyPatch(r, RoomPatch{PriceCents: &zero})
	fmt.Println(r.PriceCents, out.PriceCents, out.Capacity, e)
}
