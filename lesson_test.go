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
func TestInvalidID(t *testing.T) {
	for _, id := range []string{"oops", "0", "-2", "9223372036854775808"} {
		if w := request(Routes(), "GET", "/api/v1/rooms/"+id, ""); w.Code != 400 {
			t.Fatal(id, w.Code)
		}
	}
}
func TestRoomNotFound(t *testing.T) {
	h := Routes()
	if w := request(h, "GET", "/api/v1/rooms/7", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
	w := request(h, "GET", "/api/v1/rooms/1", "")
	if w.Code != 200 || room(t, w).ID != 1 {
		t.Fatal(w.Body.String())
	}
}
func TestMethodAndHead(t *testing.T) {
	h := Routes()
	w := request(h, "POST", "/api/v1/rooms/1", "")
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
	allow := w.Header().Get("Allow")
	if !strings.Contains(allow, "GET") || !strings.Contains(allow, "HEAD") {
		t.Fatal(allow)
	}
	if w = request(h, "HEAD", "/api/v1/rooms/1", ""); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w = request(h, "GET", "/elsewhere", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}
