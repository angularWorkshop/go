package main

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthStatusAndHeader(t *testing.T) {
	w := httptest.NewRecorder()
	http.HandlerFunc(Health).ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	r := w.Result()
	defer r.Body.Close()
	if r.StatusCode != 200 {
		t.Fatal(r.StatusCode)
	}
	m, _, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || m != "application/json" {
		t.Fatal(r.Header)
	}
}
func TestHealthJSON(t *testing.T) {
	w := httptest.NewRecorder()
	Health(w, httptest.NewRequest("GET", "/health", nil))
	var body map[string]any
	if json.Unmarshal(w.Body.Bytes(), &body) != nil || len(body) != 1 || body["status"] != "ok" {
		t.Fatal(w.Body.String())
	}
}
func TestRealHandlerRepeated(t *testing.T) {
	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		http.HandlerFunc(Health).ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
		if w.Code != 200 || !json.Valid(w.Body.Bytes()) {
			t.Fatal("handler did not produce a response")
		}
	}
}
