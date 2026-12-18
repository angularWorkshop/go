package roombook

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

type Room struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	NameKey    string   `json:"-"`
	Capacity   int      `json:"capacity"`
	PriceCents int64    `json:"priceCents"`
	Equipment  []string `json:"-"`
}
type Booking struct {
	ID       int64     `json:"id"`
	RoomID   int64     `json:"roomID"`
	UserID   int64     `json:"userID"`
	StartsAt time.Time `json:"startsAt"`
	EndsAt   time.Time `json:"endsAt"`
	Status   string    `json:"status"`
}
type Principal struct {
	ID        int64
	Role, SID string
}

var ErrInput = errors.New("invalid input")

func Normalize(raw string) (string, string, error) {
	name := strings.TrimSpace(raw)
	if n := utf8.RuneCountInString(name); n < 1 || n > 80 {
		return "", "", ErrInput
	}
	return name, strings.ToLower(name), nil
}
func (r *Room) Validate() error {
	name, key, err := Normalize(r.Name)
	if err != nil || r.Capacity < 1 || r.Capacity > 1000 || r.PriceCents < 0 || r.PriceCents > 10000000 {
		return ErrInput
	}
	r.Name, r.NameKey = name, key
	return nil
}
