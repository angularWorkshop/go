//go:build integration

package main

import (
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
)

func TestPostgresIntegration(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Fatal("DATABASE_URL required: missing infrastructure is not a skip")
	}
	db, e := sql.Open("postgres", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	for _, fail := range []bool{false, true} {
		w := httptest.NewRecorder()
		handler(db, fail).ServeHTTP(w, httptest.NewRequest("GET", "/readyz", nil))
		want := 200
		if fail {
			want = 503
		}
		if w.Code != want {
			t.Fatalf("got %d want %d", w.Code, want)
		}
	}
	w := httptest.NewRecorder()
	handler(db, false).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/rooms", nil))
	var got struct {
		Items []Room
		Total int
	}
	if e = json.Unmarshal(w.Body.Bytes(), &got); e != nil || w.Code != 200 || got.Total != 1 || len(got.Items) != 1 || got.Items[0].ID != 1 || got.Items[0].PriceCents != 1250 {
		t.Fatalf("got %s want persisted RoomBook fixture", w.Body.String())
	}
}
