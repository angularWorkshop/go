//go:build integration

package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestFindAndNoRows(t *testing.T) {
	db := testDB(t)
	r, err := FindRoom(context.Background(), db, 1)
	if err != nil || r.Name != "Cedar" {
		t.Fatal(r, err)
	}
	_, err = FindRoom(context.Background(), db, 999)
	if !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}
func TestLiteralParametersAndEmptyList(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	for _, q := range []string{"' OR 1=1 --", "%_"} {
		items, total, err := ListRooms(ctx, db, Filter{Q: q, Limit: 20})
		want := 0
		if q == "%_" {
			want = 1
		}
		if err != nil || len(items) != want || total != want || items == nil {
			t.Fatal(items, total, err)
		}
	}
}
func TestRowsReleaseAndFailure(t *testing.T) {
	db := testDB(t)
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, _, err := ListRooms(ctx, db, Filter{}); err != nil {
		t.Fatal(err)
	}
	if err := db.PingContext(ctx); err != nil {
		t.Fatal("Rows held connection", err)
	}
	mustExec(t, db, "ALTER TABLE rooms DROP CONSTRAINT rooms_capacity_check; ALTER TABLE rooms ALTER COLUMN capacity TYPE text USING capacity::text; UPDATE rooms SET capacity='not-an-integer' WHERE id=1")
	if items, _, err := ListRooms(ctx, db, Filter{}); err == nil || len(items) > 0 {
		t.Fatal("read failure became partial success", items, err)
	}
}
