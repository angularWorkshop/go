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
	Equipment  []string
}

func RenameRoom(room *Room, name string) error {
	if room == nil {
		return errors.New("room is nil")
	}
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	if n < 1 || n > 80 {
		return errors.New("name must contain 1..80 code points")
	}
	room.Name = name
	room.NameKey = strings.ToLower(name)
	return nil
}

func main() {
	r := Room{Name: "Old", NameKey: "old"}
	e := RenameRoom(&r, " СОСНА ")
	fmt.Println(r.Name, r.NameKey, e)
}
