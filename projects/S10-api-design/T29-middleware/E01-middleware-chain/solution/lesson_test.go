package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRequestIDValidation(t *testing.T) {
	for _, id := range []string{"valid_123-A", "", strings.Repeat("x", 65), "space id", "bad/trace"} {
		called := 0
		logged := 0
		h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called++; w.WriteHeader(204) }), func() string { return "generated-1" }, func(got string, d time.Duration) {
			logged++
			if d < 0 {
				t.Fatal(d)
			}
		})
		r := httptest.NewRequest("GET", "/health", nil)
		r.Header.Set("X-Request-ID", id)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		want := "generated-1"
		if id == "valid_123-A" {
			want = id
		}
		if w.Header().Get("X-Request-ID") != want || called != 1 || logged != 1 {
			t.Fatal(id, w.Header(), called, logged)
		}
	}
}
func TestHandlerCalledOnce(t *testing.T) {
	calls := 0
	h := Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(201) }), func() string { return "id-1" }, func(string, time.Duration) {})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if calls != 1 || w.Code != 201 {
		t.Fatal(calls, w.Code)
	}
}
func TestBadExternalIDNotReflected(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("X-Request-ID", "unsafe <id>")
	w := httptest.NewRecorder()
	Middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}), func() string { return "safe-1" }, func(string, time.Duration) {}).ServeHTTP(w, r)
	if w.Header().Get("X-Request-ID") != "safe-1" {
		t.Fatal(w.Header())
	}
}
