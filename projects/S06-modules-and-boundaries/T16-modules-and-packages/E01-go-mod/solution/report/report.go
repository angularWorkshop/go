package report

import (
	"example.com/roombook/catalog"
	"fmt"
)

func Summary(rooms []catalog.Room, minimum int) string {
	selected := catalog.Available(rooms, minimum)
	return fmt.Sprintf("Rooms: %d", len(selected))
}
