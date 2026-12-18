package main

import (
	"iter"
)

type Room struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	NameKey    string   `json:"-"`
	Capacity   int      `json:"capacity"`
	PriceCents int64    `json:"priceCents"`
	Equipment  []string `json:"-"`
}

func RoomsSnapshot(source map[int64]Room) iter.Seq[Room] {
	return func(yield func(Room) bool) {
		for _, r := range source {
			yield(r)
		}
	}
}
func main() {}
