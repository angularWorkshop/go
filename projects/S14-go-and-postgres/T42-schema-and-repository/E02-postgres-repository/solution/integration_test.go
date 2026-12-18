//go:build integration

package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

type roomRepo interface {
	Create(context.Context, Room) (Room, error)
	Get(context.Context, int64) (Room, error)
	Delete(context.Context, int64) error
}

func contractRoom(t *testing.T, r roomRepo) {
	t.Helper()
	ctx := context.Background()
	v, err := r.Create(ctx, Room{Name: "  Blue  Room ", Capacity: 8, PriceCents: 0})
	if err != nil || v.ID <= 0 || v.Name != "Blue  Room" {
		t.Fatal(v, err)
	}
	_, err = r.Create(ctx, Room{Name: "blue  room", Capacity: 4, PriceCents: 1})
	if !errors.Is(err, ErrConflict) {
		t.Fatal("normalized uniqueness", err)
	}
	got, err := r.Get(ctx, v.ID)
	if err != nil || got != v {
		t.Fatal(got, err)
	}
	if err = r.Delete(ctx, v.ID); err != nil {
		t.Fatal(err)
	}
	if !errors.Is(r.Delete(ctx, v.ID), ErrNotFound) {
		t.Fatal("delete absent")
	}
	if _, err = r.Create(ctx, Room{Name: "Bad", Capacity: 0}); !errors.Is(err, ErrInvalid) {
		t.Fatal("capacity", err)
	}
}
func TestMemoryAndPostgresContract(t *testing.T) {
	t.Run("memory", func(t *testing.T) { contractRoom(t, NewMemory()) })
	t.Run("pgx", func(t *testing.T) { contractRoom(t, &PostgresRoomRepository{testDB(t)}) })
}
func TestReopenAndHistory(t *testing.T) {
	db := testDB(t)
	repo := &PostgresRoomRepository{db}
	r, err := repo.Create(context.Background(), Room{Name: "Persist", Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	var schema string
	if err = db.QueryRow("SELECT current_schema()").Scan(&schema); err != nil {
		t.Fatal(err)
	}
	var reopen *sql.Conn
	reopen, err = db.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer reopen.Close()
	var got int64
	if err = reopen.QueryRowContext(context.Background(), "SELECT id FROM rooms WHERE name_key=$1", "persist").Scan(&got); err != nil || got != r.ID {
		t.Fatal(got, err)
	}
	mustExec(t, db, "INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(1,1,'2026-12-01T10:00:00Z','2026-12-01T11:00:00Z','active')")
	if !errors.Is(repo.Delete(context.Background(), 1), ErrConflict) {
		t.Fatal("history removed")
	}
}
