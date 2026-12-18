package roombook

import (
	"cmp"
	"slices"
)

func ListRooms(rooms []Room, minimum int) []Room {
	result := []Room{}
	for _, r := range rooms {
		if r.Capacity >= minimum {
			if r.Equipment != nil {
				r.Equipment = append([]string{}, r.Equipment...)
			}
			result = append(result, r)
		}
	}
	slices.SortFunc(result, func(a, b Room) int {
		if c := cmp.Compare(a.NameKey, b.NameKey); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return result
}
