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
func TestStrictCreate(t *testing.T) {
	for _, body := range []string{`{"name":"Cedar","capacity":4,"priceCents":0,"admin":true}`, `{"name":"Cedar","capacity":4} {}`, "null", "[]", "{"} {
		s := NewStore()
		if w := request(Create(s), "POST", "/api/v1/rooms", body); w.Code != 400 || len(s.Rooms) != 0 {
			t.Fatal(body, w.Code, s.Rooms)
		}
	}
}
func TestCreatedIDAndLocation(t *testing.T) {
	s := NewStore()
	h := Create(s)
	for i, name := range []string{"Cedar", "Elm"} {
		w := request(h, "POST", "/api/v1/rooms", `{"name":"`+name+`","capacity":5,"priceCents":99}`)
		created := room(t, w)
		if w.Code != 201 || created.ID != int64(i+1) || w.Header().Get("Location") == "" || s.Rooms[created.ID].Name != name {
			t.Fatal(w.Code, w.Header(), created)
		}
	}
}
func TestCreateAtomicValidation(t *testing.T) {
	s := NewStore()
	for _, body := range []string{`{"name":" ","capacity":4}`, `{"name":"Oak","capacity":1001}`, `{"name":"Oak","capacity":4,"priceCents":-1}`} {
		w := request(Create(s), "POST", "/api/v1/rooms", body)
		if w.Code != 400 || len(s.Rooms) != 0 || s.Next != 1 {
			t.Fatal(w.Code, s)
		}
	}
}
