package main

import "fmt"

type Room struct {
	ID         int64
	Name       string
	NameKey    string
	Capacity   int
	PriceCents int64
	Equipment  []string
}

func CloneRoom(room Room) Room {
	result := room
	if room.Equipment != nil {
		result.Equipment = make([]string, len(room.Equipment))
		copy(result.Equipment, room.Equipment)
	}
	return result
}

func main() {
	r := Room{ID: 1, Name: "Cedar", Capacity: 8, Equipment: []string{"screen"}}
	c := CloneRoom(r)
	c.Name = "Pine"
	c.Equipment[0] = "board"
	fmt.Println(r.Name, r.Equipment, c.Name, c.Equipment)
}
