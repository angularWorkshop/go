package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"sync"
	"unicode/utf8"
)

type Room struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	NameKey    string `json:"-"`
	Capacity   int    `json:"capacity"`
	PriceCents int64  `json:"priceCents"`
}
type Input struct {
	Name       string `json:"name"`
	Capacity   int    `json:"capacity"`
	PriceCents int64  `json:"priceCents"`
}

var ErrInvalid = errors.New("invalid")
var ErrConflict = errors.New("conflict")
var ErrMissing = errors.New("missing")

type Store struct {
	mu    sync.Mutex
	Rooms map[int64]Room
	Next  int64
}

func NewStore() *Store { return &Store{Rooms: map[int64]Room{}, Next: 1} }
func Normalize(in Input) (Input, error) {
	in.Name = strings.TrimSpace(in.Name)
	if !utf8.ValidString(in.Name) || utf8.RuneCountInString(in.Name) < 1 || utf8.RuneCountInString(in.Name) > 80 || in.Capacity < 1 || in.Capacity > 1000 || in.PriceCents < 0 || in.PriceCents > 10000000 {
		return Input{}, ErrInvalid
	}
	return in, nil
}
func (s *Store) Save(id int64, in Input) (Room, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	in, e := Normalize(in)
	if e != nil {
		return Room{}, e
	}
	if id != 0 {
		if _, ok := s.Rooms[id]; !ok {
			return Room{}, ErrMissing
		}
	}
	key := strings.ToLower(in.Name)
	for other, r := range s.Rooms {
		if other != id && r.NameKey == key {
			return Room{}, ErrConflict
		}
	}
	if id == 0 {
		id = s.Next
		s.Next++
	}
	r := Room{id, in.Name, key, in.Capacity, in.PriceCents}
	s.Rooms[id] = r
	return r, nil
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func fail(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": "Request could not be completed"}})
}

// Completed transport decoder from T26; provided for the later integration snapshots.
func readInput(w http.ResponseWriter, r *http.Request) (Input, int, string) {
	media, params, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || media != "application/json" || (params["charset"] != "" && !strings.EqualFold(params["charset"], "utf-8")) {
		return Input{}, 415, "unsupported_media_type"
	}
	r.Body = http.MaxBytesReader(w, r.Body, 65536)
	raw, e := io.ReadAll(r.Body)
	if e != nil {
		var big *http.MaxBytesError
		if errors.As(e, &big) {
			return Input{}, 413, "body_too_large"
		}
		return Input{}, 400, "invalid_json"
	}
	if !utf8.Valid(raw) {
		return Input{}, 400, "invalid_json"
	}
	var in *WireInput
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	if e = d.Decode(&in); e != nil || in == nil || in.Name == nil || in.Capacity == nil || in.PriceCents == nil {
		return Input{}, 400, "invalid_json"
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return Input{}, 400, "invalid_json"
	}
	clean, e := Normalize(Input{*in.Name, *in.Capacity, *in.PriceCents})
	if e != nil {
		return Input{}, 400, "invalid_fields"
	}
	return clean, 0, ""
}

// WireInput distinguishes missing/null fields from valid numeric zero.
type WireInput struct {
	Name       *string `json:"name"`
	Capacity   *int    `json:"capacity"`
	PriceCents *int64  `json:"priceCents"`
}

// These storage operations are supplied; mutex details are covered later.
func (s *Store) Find(id int64) (Room, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.Rooms[id]
	return r, ok
}
func (s *Store) Delete(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.Rooms[id]; !ok {
		return false
	}
	delete(s.Rooms, id)
	return true
}
func (s *Store) Snapshot() []Room {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Room, 0, len(s.Rooms))
	for _, r := range s.Rooms {
		out = append(out, r)
	}
	return out
}
