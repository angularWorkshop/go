package roombook

import (
	"context"
	"database/sql"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"sync"
	"testing"
	"time"
)

func slot() Booking {
	return Booking{RoomID: 1, UserID: 1, Start: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), End: time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)}
}
func TestDoubleBooking(t *testing.T) {
	db := testDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	a, e := db.Conn(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	b, e := db.Conn(ctx)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Close()
	var x, y int
	a.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&x)
	b.QueryRowContext(ctx, "SELECT pg_backend_pid()").Scan(&y)
	if x == y {
		t.Fatalf("got same backend %d want independent connections", x)
	}
	start := make(chan struct{})
	done := make(chan error, 2)
	var wg sync.WaitGroup
	for _, conn := range []*sql.Conn{a, b} {
		tx, e := conn.BeginTx(ctx, nil)
		if e != nil {
			t.Fatal(e)
		}
		wg.Add(1)
		go func(tx *sql.Tx) {
			defer wg.Done()
			defer tx.Rollback()
			<-start
			_, e := tx.ExecContext(ctx, "INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(1,1,'2026-12-01T10:00Z','2026-12-01T11:00Z','active')")
			if e == nil {
				e = tx.Commit()
			}
			done <- e
		}(tx)
	}
	close(start)
	wg.Wait()
	close(done)
	wins, conflicts := 0, 0
	for e := range done {
		if e == nil {
			wins++
		} else {
			var pe *pgconn.PgError
			if !errors.As(e, &pe) || pe.Code != "23P01" {
				t.Fatalf("got %v want exclusion conflict", e)
			}
			conflicts++
		}
	}
	if wins != 1 || conflicts != 1 || countRows(t, db, "bookings") != 1 {
		t.Fatalf("got wins %d conflicts %d want 1,1 and one row", wins, conflicts)
	}
}
func TestRollback(t *testing.T) {
	for _, actor := range []int64{-1, 999} {
		db := testDB(t)
		id, e := BookAndAudit(context.Background(), db, slot(), actor)
		if e == nil || id != 0 || countRows(t, db, "bookings") != 0 || countRows(t, db, "audit") != 0 {
			t.Fatalf("got id %d err %v want failure with zero rows", id, e)
		}
	}
}
func TestCancelAndReuse(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	id, e := BookAndAudit(ctx, db, slot(), 1)
	if e != nil {
		t.Fatal(e)
	}
	if e = CancelBooking(ctx, db, id); e != nil {
		t.Fatal(e)
	}
	if _, e = BookAndAudit(ctx, db, slot(), 1); e != nil {
		t.Fatalf("got %v want reusable slot", e)
	}
	var active, cancelled int
	db.QueryRow("SELECT count(*) FROM bookings WHERE status='active'").Scan(&active)
	db.QueryRow("SELECT count(*) FROM bookings WHERE status='cancelled'").Scan(&cancelled)
	if active != 1 || cancelled != 1 || countRows(t, db, "audit") != 2 {
		t.Fatalf("got active %d cancelled %d want 1,1 and two audit rows", active, cancelled)
	}
}
func TestCancelledOperation(t *testing.T) {
	db := testDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	id, e := BookAndAudit(ctx, db, slot(), 1)
	if !errors.Is(e, context.Canceled) || id != 0 || countRows(t, db, "bookings") != 0 {
		t.Fatalf("got id %d err %v want cancellation and no rows", id, e)
	}
}
