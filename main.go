package main

type Room struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	NameKey    string   `json:"-"`
	Capacity   int      `json:"capacity"`
	PriceCents int64    `json:"priceCents"`
	Equipment  []string `json:"-"`
}

type Catalog[T any, K comparable] struct {
	Items  []T
	Key    func(T) K
	Codec  func(T) string
	Filter func(T) bool
}

func (c Catalog[T, K]) Find(key K) (T, bool) {
	for _, item := range c.Items {
		if c.Key(item) == key && c.Filter(item) {
			return item, true
		}
	}
	var zero T
	return zero, false
}
func FindRoom(rooms []Room, id int64) (Room, bool) {
	catalog := Catalog[Room, int64]{Items: rooms, Key: func(r Room) int64 { return r.ID }, Codec: func(r Room) string { return r.Name }, Filter: func(Room) bool { return true }}
	return catalog.Find(id)
}
func RoomIDs(rooms []Room) []int64 {
	out := []int64{}
	for _, r := range rooms {
		out = append(out, r.ID)
	}
	return out
}

func main() {}
