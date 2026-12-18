//go:build integration

package main

import (
	"context"
	"database/sql"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRealConcurrentOverlap(t *testing.T) {
	db := testDB(t)
	body, err := os.ReadFile("constraints.sql")
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, string(body))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	var wins atomic.Int32
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := db.ExecContext(ctx, "INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(1,1,'2026-12-01T10:00:00Z','2026-12-01T11:00:00Z','active')")
			if err == nil {
				wins.Add(1)
			}
		}()
	}
	close(start)
	wg.Wait()
	if wins.Load() != 1 || countRows(t, db, "bookings") != 1 {
		t.Fatal("double booking", wins.Load())
	}
}
func TestAdjacentCancelledAndRoom(t *testing.T) {
	db := testDB(t)
	body, _ := os.ReadFile("constraints.sql")
	mustExec(t, db, string(body))
	mustExec(t, db, "INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(1,1,'2026-12-01T10:00:00Z','2026-12-01T11:00:00Z','active'),(1,1,'2026-12-01T11:00:00Z','2026-12-01T12:00:00Z','active'),(2,1,'2026-12-01T10:00:00Z','2026-12-01T11:00:00Z','active')")
	mustExec(t, db, "UPDATE bookings SET status='cancelled' WHERE id=1")
	mustExec(t, db, "INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(1,1,'2026-12-01T10:00:00Z','2026-12-01T11:00:00Z','active')")
	_ = sql.ErrNoRows
}
