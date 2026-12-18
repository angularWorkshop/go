package roombook

import (
	"database/sql"
	"errors"
)

var (
	ErrBookingNotFound  = errors.New("booking not found")
	ErrAlreadyCancelled = errors.New("booking is already cancelled")
	ErrForbidden        = errors.New("forbidden")
)

const (
	StatusActive    = "active"
	StatusCancelled = "cancelled"
)

type CancelInput struct {
	UserID string `json:"user_id"`
	Reason string `json:"reason"`
}

type Booking struct {
	ID      string
	UserID  string
	Room    string
	Status  string
	Version int
}

type BookingStore struct{ db *sql.DB }

func NewBookingStore(db *sql.DB) *BookingStore { return &BookingStore{db: db} }

func (s *BookingStore) Insert(booking Booking) error {
	if booking.Status == "" {
		booking.Status = StatusActive
	}
	if booking.Version == 0 {
		booking.Version = 1
	}
	_, e := s.db.Exec("INSERT INTO bookings(id,user_id,room,status,version) VALUES($1,$2,$3,$4,$5)", booking.ID, booking.UserID, booking.Room, booking.Status, booking.Version)
	return e
}

func (s *BookingStore) Find(id string) (Booking, bool) {
	var booking Booking
	e := s.db.QueryRow("SELECT id,user_id,room,status,version FROM bookings WHERE id=$1", id).Scan(&booking.ID, &booking.UserID, &booking.Room, &booking.Status, &booking.Version)
	if e != nil {
		return Booking{}, false
	}
	return booking, true
}

func (s *BookingStore) Save(booking Booking) error {
	_, e := s.db.Exec("UPDATE bookings SET user_id=$2,room=$3,status=$4,version=$5 WHERE id=$1", booking.ID, booking.UserID, booking.Room, booking.Status, booking.Version)
	return e
}

func (s *BookingStore) Count() int {
	var n int
	s.db.QueryRow("SELECT count(*) FROM bookings").Scan(&n)
	return n
}
