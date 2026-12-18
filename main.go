package main

import (
	"fmt"
	"time"
)

func main() {
	s := NewBookings()
	start := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	b, e := s.CreateBooking(1, 7, start, start.Add(time.Hour))
	fmt.Println(b.ID, b.Status, e)
}
