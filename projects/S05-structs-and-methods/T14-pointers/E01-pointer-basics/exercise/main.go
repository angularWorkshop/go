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
	_ = errors.New
	_ = strings.TrimSpace
	_ = utf8.RuneCountInString
	return nil
}

func main() {
	r := Room{Name: "Old", NameKey: "old"}
	e := RenameRoom(&r, " СОСНА ")
	fmt.Println(r.Name, r.NameKey, e)
}
