package main

import (
	"net/http/httptest"
	"sync"
	"testing"
)

func TestHTTPBoundaries(t *testing.T) {
	h := handler(nil, false)
	for _, c := range []struct {
		path string
		want int
	}{{"/healthz", 200}, {"/readyz", 503}, {"/api/v1/rooms", 500}, {"/missing", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", c.path, nil))
		if w.Code != c.want {
			t.Fatalf("%s got %d want %d", c.path, w.Code, c.want)
		}
	}
}
func TestConcurrentHealth(t *testing.T) {
	h := handler(nil, false)
	var wg sync.WaitGroup
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
			if w.Code != 200 {
				t.Errorf("got %d want 200", w.Code)
			}
		}()
	}
	wg.Wait()
}
