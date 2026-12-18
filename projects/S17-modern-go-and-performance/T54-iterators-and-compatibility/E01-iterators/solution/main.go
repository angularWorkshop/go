package main

import (
	"iter"
	"sort"
)

type Room struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	NameKey    string   `json:"-"`
	Capacity   int      `json:"capacity"`
	PriceCents int64    `json:"priceCents"`
	Equipment  []string `json:"-"`
}

func cloneRoom(r Room) Room {
	if r.Equipment != nil {
		equipment := make([]string, len(r.Equipment))
		copy(equipment, r.Equipment)
		r.Equipment = equipment
	}
	return r
}

func RoomsSnapshot(source map[int64]Room) iter.Seq[Room] {
	snapshot := make([]Room, 0, len(source))
	for _, r := range source {
		snapshot = append(snapshot, cloneRoom(r))
	}
	sort.Slice(snapshot, func(i, j int) bool { return snapshot[i].ID < snapshot[j].ID })
	return func(yield func(Room) bool) {
		for _, r := range snapshot {
			if !yield(cloneRoom(r)) {
				return
			}
		}
	}
}

func main() {}
