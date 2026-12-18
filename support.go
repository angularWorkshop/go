package main

import (
	"errors"
	"sort"
	"time"
)

var ErrInvalid = errors.New("invalid")
var ErrConflict = errors.New("conflict")
var ErrMissing = errors.New("missing")

type Booking struct {
	ID, RoomID, UserID int64
	StartsAt, EndsAt   time.Time
	Status             string
}
type BookingService struct {
	Rooms map[int64]bool
	Rows  map[int64]Booking
	Next  int64
}

func NewBookings() *BookingService {
	return &BookingService{map[int64]bool{1: true, 2: true}, map[int64]Booking{}, 1}
}
func (s *BookingService) GetBooking(id int64) (Booking, error) {
	b, ok := s.Rows[id]
	if !ok {
		return Booking{}, ErrMissing
	}
	return b, nil
}
func (s *BookingService) ListBookings(userID int64) []Booking {
	out := []Booking{}
	for _, b := range s.Rows {
		if b.UserID == userID {
			out = append(out, b)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
