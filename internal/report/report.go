package report

import (
	"example.com/roombook/internal/catalog"
	"fmt"
)

func Summary(c *catalog.Catalog) string {
	return fmt.Sprintf("Rooms: %d\nSeats: %d\n", c.Count(), c.Seats())
}
