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
	_ = errors.New
	_ = strings.TrimSpace
	_ = utf8.RuneCountInString
	return Room{}, nil
}
func FilterRooms(rooms []Room, minSeats int) []Room { return rooms }

func main() {
	r, e := NewRoom(1, " Cedar ", 8, 199)
	fmt.Println(r.Name, r.NameKey, r.Capacity, r.PriceCents, e)
	fmt.Println(len(FilterRooms([]Room{r}, 8)))
}
