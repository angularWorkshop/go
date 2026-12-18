package main

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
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

func cloneRoom(room Room) Room {
	if room.Equipment != nil {
		room.Equipment = append([]string{}, room.Equipment...)
	}
	return room
}

type Catalog struct{ rooms map[int64]Room }

func (catalog *Catalog) Add(room Room) error {
	_ = cmp.Compare[int64]
	_ = errors.New
	_ = slices.Sort[[]int]
	_ = strings.TrimSpace
	_ = utf8.RuneCountInString
	return nil
}
func (catalog *Catalog) Find(id int64) (Room, bool) { return Room{}, false }
func (catalog *Catalog) List() []Room               { return []Room{} }
func (catalog *Catalog) Delete(id int64) error      { return nil }

func main() {
	var c Catalog
	e := c.Add(Room{ID: 1, Name: " Cedar ", Capacity: 8, PriceCents: 199})
	r, ok := c.Find(1)
	fmt.Println(r.Name, r.NameKey, ok, e)
	fmt.Println(len(c.List()))
	fmt.Println(c.Delete(1), len(c.List()))
}
