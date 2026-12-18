package main

import (
	"time"
)

func (s *BookingService) CreateBooking(roomID, userID int64, start, end time.Time) (Booking, error) {
	if roomID <= 0 || userID <= 0 || start.IsZero() || end.IsZero() || !start.Before(end) {
		return Booking{}, ErrInvalid
	}
	if !s.Rooms[roomID] {
		return Booking{}, ErrMissing
	}
	start, end = start.UTC(), end.UTC()
	for _, b := range s.Rows {
		if b.RoomID == roomID && b.Status == "active" && start.Before(b.EndsAt) && b.StartsAt.Before(end) {
			return Booking{}, ErrConflict
		}
	}
	b := Booking{s.Next, roomID, userID, start, end, "active"}
	s.Next++
	s.Rows[b.ID] = b
	return b, nil
}
func (s *BookingService) CancelBooking(id, userID int64) (Booking, error) {
	b, ok := s.Rows[id]
	if !ok || b.UserID != userID {
		return Booking{}, ErrMissing
	}
	b.Status = "cancelled"
	s.Rows[id] = b
	return b, nil
}
