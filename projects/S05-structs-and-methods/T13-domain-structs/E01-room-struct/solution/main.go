package main

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

type Room struct {
	ID         int64
	Name       string
	NameKey    string
	Capacity   int
	PriceCents int64
}

func NewRoom(id int64, rawName string, capacity int, priceCents int64) (Room, error) {
	name := strings.TrimSpace(rawName)
	if id <= 0 || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 80 || capacity < 1 || capacity > 1000 || priceCents < 0 || priceCents > 10000000 {
		return Room{}, errors.New("invalid room fields")
	}
	return Room{ID: id, Name: name, NameKey: strings.ToLower(name), Capacity: capacity, PriceCents: priceCents}, nil
}
func FilterRooms(rooms []Room, minSeats int) []Room {
	result := []Room{}
	for _, room := range rooms {
		if room.Capacity >= minSeats {
			result = append(result, room)
		}
	}
	return result
}

func main() {
	r, e := NewRoom(1, " Cedar ", 8, 199)
	fmt.Println(r.Name, r.NameKey, r.Capacity, r.PriceCents, e)
	fmt.Println(len(FilterRooms([]Room{r}, 8)))
}
