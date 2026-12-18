package roombook

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var ErrDuplicate = errors.New("duplicate room")
var ErrInvalid = errors.New("invalid room")
var ErrRoomNotFound = errors.New("room not found")

type Catalog struct{ rooms map[int64]Room }

func NewCatalog() *Catalog { return &Catalog{rooms: map[int64]Room{}} }
func cloneRoom(r Room) Room {
	if r.Equipment != nil {
		r.Equipment = append([]string{}, r.Equipment...)
	}
	return r
}
func (c *Catalog) Add(r Room) error {
	r.Name = strings.TrimSpace(r.Name)
	r.NameKey = strings.ToLower(r.Name)
	if r.ID <= 0 || !utf8.ValidString(r.Name) || utf8.RuneCountInString(r.Name) < 1 || utf8.RuneCountInString(r.Name) > 80 || r.Capacity < 1 || r.Capacity > 1000 || r.PriceCents < 0 || r.PriceCents > 10000000 {
		return ErrInvalid
	}
	if _, ok := c.rooms[r.ID]; ok {
		return ErrDuplicate
	}
	for _, old := range c.rooms {
		if old.NameKey == r.NameKey {
			return ErrDuplicate
		}
	}
	c.rooms[r.ID] = cloneRoom(r)
	return nil
}
func (c *Catalog) Find(id int64) (Room, error) {
	r, ok := c.rooms[id]
	if !ok {
		return Room{}, ErrRoomNotFound
	}
	return cloneRoom(r), nil
}
func (c *Catalog) Count() int { return len(c.rooms) }
