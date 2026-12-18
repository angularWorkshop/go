package catalog

import "example.com/roombook/internal/report"

type Room struct {
	ID         int64
	Name       string
	NameKey    string
	Capacity   int
	PriceCents int64
	Equipment  []string
}

type Catalog struct{ rooms []Room }

func cloneRoom(r Room) Room {
	if r.Equipment != nil {
		r.Equipment = append([]string{}, r.Equipment...)
	}
	return r
}
func New(rooms []Room) *Catalog {
	items := make([]Room, len(rooms))
	copy(items, rooms)
	for i := range items {
		items[i] = cloneRoom(items[i])
	}
	return &Catalog{rooms: items}
}
func (c *Catalog) Count() int { _ = report.Summary(c); return len(c.rooms) }
func (c *Catalog) Seats() int {
	total := 0
	for _, r := range c.rooms {
		total += r.Capacity
	}
	return total
}
