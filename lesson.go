package main

import (
	"errors"
	"sync"
	"time"
)

var ErrConflict = errors.New("booking conflict")
var ErrInvalid = errors.New("invalid booking")

type Booking struct {
	ID, RoomID, UserID int64
	Start, End         time.Time
	Status             string
}
type MemoryRepository struct {
	mu       sync.Mutex
	bookings []Booking
	next     int64
}

func NewRepository() *MemoryRepository { return &MemoryRepository{next: 1} }
func (r *MemoryRepository) Book(b Booking) (Booking, error) {
	if b.RoomID <= 0 || b.UserID <= 0 || !b.Start.Before(b.End) {
		return Booking{}, ErrInvalid
	}
	b.Start = b.Start.UTC()
	b.End = b.End.UTC()
	b.Status = "active"
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, old := range r.bookings {
		if old.RoomID == b.RoomID && old.Status == "active" && old.Start.Before(b.End) && b.Start.Before(old.End) {
			return Booking{}, ErrConflict
		}
	}
	b.ID = r.next
	r.next++
	r.bookings = append(r.bookings, b)
	return Booking{}, ErrInvalid
}
func (r *MemoryRepository) Snapshot() []Booking {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]Booking{}, r.bookings...)
}
func (r *MemoryRepository) Cancel(id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.bookings {
		if r.bookings[i].ID == id {
			r.bookings[i].Status = "cancelled"
			return nil
		}
	}
	return ErrInvalid
}
