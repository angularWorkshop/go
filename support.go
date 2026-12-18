package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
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
type wireInput struct {
	Name       *string `json:"name"`
	Capacity   *int    `json:"capacity"`
	PriceCents *int64  `json:"priceCents"`
}

var ErrInvalid = errors.New("invalid")
var ErrConflict = errors.New("conflict")
var ErrMissing = errors.New("missing")

func Normalize(in Input) (Input, error) {
	in.Name = strings.TrimSpace(in.Name)
	if !utf8.ValidString(in.Name) || utf8.RuneCountInString(in.Name) < 1 || utf8.RuneCountInString(in.Name) > 80 || in.Capacity < 1 || in.Capacity > 1000 || in.PriceCents < 0 || in.PriceCents > 10000000 {
		return Input{}, ErrInvalid
	}
	return in, nil
}

type Repository interface {
	Save(int64, Input) (Room, error)
	Get(int64) (Room, error)
	List() []Room
	Delete(int64) error
}
type Memory struct {
	mu   sync.Mutex
	Rows map[int64]Room
	Next int64
}

func NewMemory() *Memory { return &Memory{Rows: map[int64]Room{}, Next: 1} }
func (m *Memory) Save(id int64, in Input) (Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id != 0 {
		if _, ok := m.Rows[id]; !ok {
			return Room{}, ErrMissing
		}
	}
	key := strings.ToLower(in.Name)
	for other, r := range m.Rows {
		if other != id && r.NameKey == key {
			return Room{}, ErrConflict
		}
	}
	if id == 0 {
		id = m.Next
		m.Next++
	}
	r := Room{id, in.Name, key, in.Capacity, in.PriceCents}
	m.Rows[id] = r
	return r, nil
}
func (m *Memory) Get(id int64) (Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.Rows[id]
	if !ok {
		return Room{}, ErrMissing
	}
	return r, nil
}
func (m *Memory) List() []Room {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Room{}
	for _, r := range m.Rows {
		out = append(out, r)
	}
	return out
}
func (m *Memory) Delete(id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.Rows[id]; !ok {
		return ErrMissing
	}
	delete(m.Rows, id)
	return nil
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": "Request could not be completed"}})
}
func domainError(w http.ResponseWriter, e error) {
	switch {
	case errors.Is(e, ErrInvalid):
		fail(w, 400, "invalid_fields")
	case errors.Is(e, ErrConflict):
		fail(w, 409, "conflict")
	case errors.Is(e, ErrMissing):
		fail(w, 404, "not_found")
	default:
		fail(w, 500, "internal_error")
	}
}
func decodeInput(w http.ResponseWriter, r *http.Request) (Input, int, string) {
	media, params, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || media != "application/json" || (params["charset"] != "" && !strings.EqualFold(params["charset"], "utf-8")) {
		return Input{}, 415, "unsupported_media_type"
	}
	raw, e := io.ReadAll(http.MaxBytesReader(w, r.Body, 65536))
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
	var in *wireInput
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || in == nil || in.Name == nil || in.Capacity == nil || in.PriceCents == nil {
		return Input{}, 400, "invalid_json"
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return Input{}, 400, "invalid_json"
	}
	return Input{*in.Name, *in.Capacity, *in.PriceCents}, 0, ""
}
func listForService(s *Service) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, queryError := url.ParseQuery(r.URL.RawQuery)
		if queryError != nil {
			fail(w, 400, "invalid_query")
			return
		}
		for key, values := range q {
			if !slices.Contains([]string{"q", "minCapacity", "sort", "limit", "offset"}, key) || len(values) != 1 {
				fail(w, 400, "invalid_query")
				return
			}
		}
		parse := func(key string, def, min, max int) (int, bool) {
			raw, ok := q[key]
			if !ok {
				return def, true
			}
			n, e := strconv.Atoi(raw[0])
			return n, e == nil && n >= min && n <= max
		}
		minimum, ok := parse("minCapacity", 1, 1, 1000)
		if !ok {
			fail(w, 400, "invalid_query")
			return
		}
		limit, ok := parse("limit", 20, 1, 50)
		if !ok {
			fail(w, 400, "invalid_query")
			return
		}
		offset, ok := parse("offset", 0, 0, int(^uint(0)>>1))
		if !ok {
			fail(w, 400, "invalid_query")
			return
		}
		order := q.Get("sort")
		if order == "" {
			order = "name"
		}
		if order != "name" && order != "price" {
			fail(w, 400, "invalid_query")
			return
		}
		needle := strings.ToLower(strings.TrimSpace(q.Get("q")))
		items := []Room{}
		for _, item := range s.List() {
			if item.Capacity >= minimum && strings.Contains(item.NameKey, needle) {
				items = append(items, item)
			}
		}
		sort.Slice(items, func(i, j int) bool {
			a, b := items[i], items[j]
			if order == "price" {
				if a.PriceCents != b.PriceCents {
					return a.PriceCents < b.PriceCents
				}
			} else if a.NameKey != b.NameKey {
				return a.NameKey < b.NameKey
			}
			return a.ID < b.ID
		})
		total := len(items)
		if offset > total {
			offset = total
		}
		end := total
		if limit < total-offset {
			end = offset + limit
		}
		writeJSON(w, 200, map[string]any{"items": items[offset:end], "total": total})
	})
}

func Routes(s *Service) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/rooms", listForService(s))
	idOf := func(w http.ResponseWriter, r *http.Request) (int64, bool) {
		id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if e != nil || id <= 0 {
			fail(w, 400, "invalid_id")
			return 0, false
		}
		return id, true
	}
	mux.HandleFunc("GET /api/v1/rooms/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := idOf(w, r)
		if !ok {
			return
		}
		room, e := s.Get(id)
		if e != nil {
			domainError(w, e)
			return
		}
		writeJSON(w, 200, room)
	})
	save := func(replace bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var id int64
			if replace {
				var ok bool
				id, ok = idOf(w, r)
				if !ok {
					return
				}
			}
			in, status, code := decodeInput(w, r)
			if status != 0 {
				fail(w, status, code)
				return
			}
			var room Room
			var e error
			if replace {
				room, e = s.Update(id, in)
			} else {
				room, e = s.Create(in)
			}
			if e != nil {
				domainError(w, e)
				return
			}
			if replace {
				writeJSON(w, 200, room)
			} else {
				w.Header().Set("Location", "/api/v1/rooms/"+strconv.FormatInt(room.ID, 10))
				writeJSON(w, 201, room)
			}
		}
	}
	mux.HandleFunc("POST /api/v1/rooms", save(false))
	mux.HandleFunc("PUT /api/v1/rooms/{id}", save(true))
	mux.HandleFunc("DELETE /api/v1/rooms/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := idOf(w, r)
		if !ok {
			return
		}
		if e := s.Delete(id); e != nil {
			domainError(w, e)
			return
		}
		w.WriteHeader(204)
	})
	return mux
}
