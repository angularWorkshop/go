package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type pingFunc func(context.Context) error

func (f pingFunc) PingContext(c context.Context) error { return f(c) }

type recorder struct {
	calls   int
	route   string
	status  int
	elapsed time.Duration
}

func (m *recorder) Observe(route string, status int, d time.Duration) {
	m.calls++
	m.route = route
	m.status = status
	m.elapsed = d
}
func TestLiveAndReady(t *testing.T) {
	calls := 0
	db := pingFunc(func(c context.Context) error {
		calls++
		d, ok := c.Deadline()
		if !ok || time.Until(d) > time.Second {
			t.Error("missing bounded context")
		}
		return errors.New("private database diagnostic")
	})
	h := Health(db, 20*time.Millisecond)
	for _, tc := range []struct {
		path string
		want int
	}{{"/health/live", 200}, {"/health/ready", 503}, {"/unknown", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
		if w.Code != tc.want {
			t.Fatal(tc, w.Code)
		}
		if tc.path == "/health/live" && calls != 0 {
			t.Fatal("live queried DB")
		}
		if w.Body.String() == "private database diagnostic" {
			t.Fatal("diagnostic leak")
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
	h = Health(pingFunc(func(context.Context) error { return nil }), time.Second)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/health/ready", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
func TestReadyCancellation(t *testing.T) {
	h := Health(pingFunc(func(c context.Context) error { <-c.Done(); return c.Err() }), 5*time.Millisecond)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/health/ready", nil))
	if w.Code != 503 {
		t.Fatal(w.Code)
	}
}
func TestBoundedMetrics(t *testing.T) {
	for _, path := range []string{"/api/v1/rooms/1", "/api/v1/rooms/999", "/unknown?token=fixture"} {
		if MetricRoute(path) != "unmatched" {
			t.Fatal("raw label")
		}
	}
	if MetricRoute("/api/v1/rooms") != "/api/v1/rooms" {
		t.Fatal("collection label")
	}
	for _, explicit := range []bool{false, true} {
		m := new(recorder)
		h := Measure(m, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if explicit {
				w.WriteHeader(201)
				w.WriteHeader(500)
			}
			_, _ = w.Write([]byte("ok"))
		}))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/rooms/999?token=fixture", nil))
		want := 200
		if explicit {
			want = 201
		}
		if m.calls != 1 || m.status != want || m.route != "unmatched" || m.elapsed < 0 {
			t.Fatal(m)
		}
	}
}
