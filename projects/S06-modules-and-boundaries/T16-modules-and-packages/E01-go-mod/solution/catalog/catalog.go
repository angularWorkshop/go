package catalog

type Room struct {
	ID         int64
	Name       string
	NameKey    string
	Capacity   int
	PriceCents int64
	Equipment  []string
}

func cloneRoom(r Room) Room {
	if r.Equipment != nil {
		r.Equipment = append([]string{}, r.Equipment...)
	}
	return r
}
func Available(rooms []Room, minimum int) []Room {
	result := []Room{}
	for _, r := range rooms {
		if r.Capacity >= minimum {
			result = append(result, cloneRoom(r))
		}
	}
	return result
}
