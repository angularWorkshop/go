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
func envelope(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var body struct {
		Error struct{ Code, Message string }
	}
	if json.Unmarshal(w.Body.Bytes(), &body) != nil || w.Code != status || body.Error.Code != code || body.Error.Message == "" || w.Header().Get("Content-Type") != "application/json" {
		t.Fatal(w.Code, w.Header(), w.Body.String())
	}
}
func TestOversizeBody(t *testing.T) {
	for _, body := range []string{strings.Repeat(" ", 65537), `{"name":"Oak","capacity":4}` + strings.Repeat(" ", 65536)} {
		s := NewStore()
		envelope(t, request(BoundedCreate(s), "POST", "/api/v1/rooms", body), 413, "body_too_large")
		if len(s.Rooms) != 0 {
			t.Fatal("partial write")
		}
	}
}
func TestMediaType(t *testing.T) {
	for _, media := range []string{"text/plain", "", "application/json; charset=latin1"} {
		r := httptest.NewRequest("POST", "/api/v1/rooms", strings.NewReader(`{"name":"Oak","capacity":4}`))
		r.Header.Set("Content-Type", media)
		w := httptest.NewRecorder()
		BoundedCreate(NewStore()).ServeHTTP(w, r)
		envelope(t, w, 415, "unsupported_media_type")
	}
}
func TestErrorEnvelope(t *testing.T) {
	for _, tc := range []struct{ body, code string }{{"{", "invalid_json"}, {`{"name":"","capacity":4,"priceCents":0}`, "invalid_fields"}, {`{"name":"Oak","capacity":4,"role":"admin"}`, "invalid_json"}} {
		envelope(t, request(BoundedCreate(NewStore()), "POST", "/api/v1/rooms", tc.body), 400, tc.code)
	}
}
