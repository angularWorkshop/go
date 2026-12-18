package roombook

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

type Room struct {
	ID         int64    `json:"room_id"`
	Name       string   `json:"name"`
	NameKey    string   `json:"-"`
	Capacity   int      `json:"capacity"`
	PriceCents int64    `json:"priceCents"`
	Equipment  []string `json:"-"`
}
type ValidationError struct{ Field, Reason string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Reason }

type wireRoom struct {
	ID         *int64  `json:"id"`
	Name       *string `json:"name"`
	Capacity   *int    `json:"capacity"`
	PriceCents *int64  `json:"priceCents"`
}

func normalizeRoom(r Room) (Room, error) {
	r.Name = strings.TrimSpace(r.Name)
	switch {
	case r.ID < 1:
		return Room{}, &ValidationError{"id", "out of range"}
	case r.Name == "":
		return Room{}, &ValidationError{"name", "required"}
	case !utf8.ValidString(r.Name) || utf8.RuneCountInString(r.Name) > 80:
		return Room{}, &ValidationError{"name", "invalid length or encoding"}
	case r.Capacity < 1 || r.Capacity > 1000:
		return Room{}, &ValidationError{"capacity", "out of range"}
	case r.PriceCents < 0 || r.PriceCents > 10000000:
		return Room{}, &ValidationError{"priceCents", "out of range"}
	}
	r.NameKey = strings.ToLower(r.Name)
	return r, nil
}
func fromWire(w wireRoom) (Room, error) {
	switch {
	case w.ID == nil:
		return Room{}, &ValidationError{"id", "required"}
	case w.Name == nil:
		return Room{}, &ValidationError{"name", "required"}
	case w.Capacity == nil:
		return Room{}, &ValidationError{"capacity", "required"}
	case w.PriceCents == nil:
		return Room{}, &ValidationError{"priceCents", "required"}
	}
	return normalizeRoom(Room{ID: *w.ID, Name: *w.Name, Capacity: *w.Capacity, PriceCents: *w.PriceCents})
}
func EncodeRoom(r Room) ([]byte, error) {
	r, err := normalizeRoom(r)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct{}{})
}
func DecodeRoom(data []byte) (Room, error) {
	if !utf8.Valid(data) {
		return Room{}, errors.New("invalid UTF-8 JSON")
	}
	var w wireRoom
	if err := json.Unmarshal(data, &w); err != nil {
		return Room{}, err
	}
	return fromWire(w)
}
