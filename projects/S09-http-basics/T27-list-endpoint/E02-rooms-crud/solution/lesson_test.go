package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func room(t *testing.T, w *httptest.ResponseRecorder) Room {
	t.Helper()
	var r Room
	if e := json.Unmarshal(w.Body.Bytes(), &r); e != nil {
		t.Fatal(e)
	}
	return r
}
func TestNormalizedDuplicate(t *testing.T) {
	s := NewStore()
	h := CRUD(s)
	w := request(h, "POST", "/api/v1/rooms", `{"name":" Cedar ","capacity":8,"priceCents":100}`)
	if w.Code != 201 {
		t.Fatal(w.Code)
	}
	w = request(h, "POST", "/api/v1/rooms", `{"name":"cedar","capacity":4,"priceCents":0}`)
	if w.Code != 409 || len(s.Rooms) != 1 {
		t.Fatal(w.Code, s.Rooms)
	}
}
func TestDeleteTwice(t *testing.T) {
	s := NewStore()
	_, _ = s.Save(0, Input{"Oak", 4, 0})
	h := CRUD(s)
	w := request(h, "DELETE", "/api/v1/rooms/1", "")
	if w.Code != 204 || w.Body.Len() != 0 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = request(h, "DELETE", "/api/v1/rooms/1", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}
func TestCRUDThroughMux(t *testing.T) {
	s := NewStore()
	h := CRUD(s)
	w := request(h, "POST", "/api/v1/rooms", `{"name":"Oak","capacity":4,"priceCents":100}`)
	id := room(t, w).ID
	if id <= 0 {
		t.Fatal(id)
	}
	w = request(h, "PUT", "/api/v1/rooms/1", `{"name":"Elm","capacity":6,"priceCents":200}`)
	if w.Code != 200 || room(t, w).ID != id {
		t.Fatal(w.Body.String())
	}
	w = request(h, "GET", "/api/v1/rooms/1", "")
	if room(t, w).Name != "Elm" {
		t.Fatal(w.Body.String())
	}
	if w = request(h, "PUT", "/api/v1/rooms/1", `{"name":"Ash"}`); w.Code != 400 || s.Rooms[id].Name != "Elm" {
		t.Fatal(w.Code, s.Rooms)
	}
	if w = request(h, "PATCH", "/api/v1/rooms/1", ""); w.Code != 405 {
		t.Fatal(w.Code)
	}
}
