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
	if catalog == nil {
		return errors.New("catalog is nil")
	}
	room.Name = strings.TrimSpace(room.Name)
	room.NameKey = strings.ToLower(room.Name)
	n := utf8.RuneCountInString(room.Name)
	if room.ID <= 0 || n < 1 || n > 80 || room.Capacity < 1 || room.Capacity > 1000 || room.PriceCents < 0 || room.PriceCents > 10000000 {
		return errors.New("invalid room")
	}
	if _, ok := catalog.rooms[room.ID]; ok {
		return errors.New("duplicate ID")
	}
	for _, existing := range catalog.rooms {
		if existing.NameKey == room.NameKey {
			return errors.New("duplicate name")
		}
	}
	if catalog.rooms == nil {
		catalog.rooms = make(map[int64]Room)
	}
	catalog.rooms[room.ID] = cloneRoom(room)
	return nil
}
func (catalog *Catalog) Find(id int64) (Room, bool) {
	if catalog == nil {
		return Room{}, false
	}
	room, ok := catalog.rooms[id]
	return cloneRoom(room), ok
}
func (catalog *Catalog) List() []Room {
	result := []Room{}
	if catalog == nil {
		return result
	}
	for _, room := range catalog.rooms {
		result = append(result, cloneRoom(room))
	}
	slices.SortFunc(result, func(a, b Room) int {
		if a.NameKey != b.NameKey {
			return cmp.Compare(a.NameKey, b.NameKey)
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return result
}
func (catalog *Catalog) Delete(id int64) error {
	if catalog == nil {
		return errors.New("catalog is nil")
	}
	if _, ok := catalog.rooms[id]; !ok {
		return errors.New("room not found")
	}
	delete(catalog.rooms, id)
	return nil
}

func main() {
	var c Catalog
	e := c.Add(Room{ID: 1, Name: " Cedar ", Capacity: 8, PriceCents: 199})
	r, ok := c.Find(1)
	fmt.Println(r.Name, r.NameKey, ok, e)
	fmt.Println(len(c.List()))
	fmt.Println(c.Delete(1), len(c.List()))
}
