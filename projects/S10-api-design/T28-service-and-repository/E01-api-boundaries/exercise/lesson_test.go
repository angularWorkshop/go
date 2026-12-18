package main

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPCompatibility(t *testing.T) {
	s := NewService(NewMemory())
	h := Routes(s)
	call := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	w := call("POST", "/api/v1/rooms", `{"name":" Cedar ","capacity":4,"priceCents":100}`)
	if w.Code != 201 || w.Header().Get("Location") != "/api/v1/rooms/1" {
		t.Fatal(w.Code, w.Header())
	}
	if w = call("PUT", "/api/v1/rooms/1", `{"name":"Elm","capacity":8,"priceCents":200}`); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w = call("GET", "/api/v1/rooms/1", ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	var room Room
	_ = json.Unmarshal(w.Body.Bytes(), &room)
	if room.ID != 1 || room.Name != "Elm" {
		t.Fatal(room)
	}
	if w = call("GET", "/api/v1/rooms?limit=1", ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w = call("DELETE", "/api/v1/rooms/1", ""); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w = call("DELETE", "/api/v1/rooms/1", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}
func TestCentralNormalization(t *testing.T) {
	m := NewMemory()
	s := NewService(m)
	r, e := s.Create(Input{" Cedar ", 4, 0})
	if e != nil || r.Name != "Cedar" || r.NameKey != "cedar" {
		t.Fatal(r, e)
	}
	_, e = s.Create(Input{"CEDAR", 8, 0})
	if !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	_, e = s.Update(r.ID, Input{" Elm ", 5, 0})
	if e != nil || m.Rows[r.ID].Name != "Elm" {
		t.Fatal(e, m.Rows)
	}
}
func TestServiceWithoutHTTP(t *testing.T) {
	m := NewMemory()
	s := NewService(m)
	if _, e := s.Create(Input{"Oak", 0, 1}); !errors.Is(e, ErrInvalid) || len(m.Rows) != 0 {
		t.Fatal(e, m.Rows)
	}
	r, e := s.Create(Input{"Oak", 1, 0})
	if e != nil {
		t.Fatal(e)
	}
	got, e := s.Get(r.ID)
	if e != nil || got.ID != r.ID {
		t.Fatal(got, e)
	}
}
