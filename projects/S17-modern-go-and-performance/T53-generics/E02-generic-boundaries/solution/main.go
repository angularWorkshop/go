package main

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

func FindRoom(rooms []Room, id int64) (Room, bool) {
	for _, room := range rooms {
		if room.ID == id {
			return cloneRoom(room), true
		}
	}
	return Room{}, false
}
func RoomIDs(rooms []Room) []int64 {
	out := make([]int64, 0, len(rooms))
	for _, room := range rooms {
		out = append(out, room.ID)
	}
	return unique(out)
}
func unique[T comparable](items []T) []T {
	out := make([]T, 0, len(items))
	seen := map[T]bool{}
	for _, v := range items {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func main() {}
