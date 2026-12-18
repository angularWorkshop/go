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
func fixture() *Store {
	s := NewStore()
	_, _ = s.Save(0, Input{"Cedar", 8, 100})
	_, _ = s.Save(0, Input{"Elm", 4, 100})
	_, _ = s.Save(0, Input{"100%_Hall", 2, 50})
	return s
}
func TestInvalidQuery(t *testing.T) {
	for _, q := range []string{"limit=0", "limit=51", "limit=x", "offset=-1", "minCapacity=0", "sort=desc", "unknown=1", "limit="} {
		if w := request(List(fixture()), "GET", "/api/v1/rooms?"+q, ""); w.Code != 400 {
			t.Fatal(q, w.Code)
		}
	}
}
func TestStablePriceOrder(t *testing.T) {
	for i := 0; i < 10; i++ {
		w := request(List(fixture()), "GET", "/api/v1/rooms?sort=price", "")
		var b struct {
			Items []Room
			Total int
		}
		if json.Unmarshal(w.Body.Bytes(), &b) != nil || len(b.Items) != 3 || b.Items[0].ID != 3 || b.Items[1].ID != 1 || b.Items[2].ID != 2 {
			t.Fatal(w.Body.String())
		}
	}
}
func TestTotalBeforePagination(t *testing.T) {
	w := request(List(fixture()), "GET", "/api/v1/rooms?minCapacity=4&limit=1&offset=1", "")
	var b struct {
		Items []Room
		Total int
	}
	_ = json.Unmarshal(w.Body.Bytes(), &b)
	if b.Total != 2 || len(b.Items) != 1 || b.Items[0].ID != 2 {
		t.Fatal(w.Body.String())
	}
	for _, q := range []string{"q=%25_", "offset=999999", "q=missing"} {
		w = request(List(fixture()), "GET", "/api/v1/rooms?"+q, "")
		if strings.Contains(w.Body.String(), "null") {
			t.Fatal(w.Body.String())
		}
	}
	w = request(List(fixture()), "GET", "/api/v1/rooms?q=%25_", "")
	_ = json.Unmarshal(w.Body.Bytes(), &b)
	if b.Total != 1 || b.Items[0].ID != 3 {
		t.Fatal(w.Body.String())
	}
}
