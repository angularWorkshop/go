//go:build integration

package main

import (
	"context"
	"testing"
	"time"
)

func bookingFixture() Booking {
	return Booking{RoomID: 1, UserID: 1, Start: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), End: time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC)}
}
func TestAtomicSuccess(t *testing.T) {
	db := testDB(t)
	id, err := BookAndAudit(context.Background(), db, bookingFixture(), 1)
	if err != nil || id <= 0 || countRows(t, db, "bookings") != 1 || countRows(t, db, "audit") != 1 {
		t.Fatal(id, err)
	}
}
func TestStatementRollbackAndCommitError(t *testing.T) {
	for _, actor := range []int64{-1, 999} {
		t.Run(string(rune(actor+1000)), func(t *testing.T) {
			db := testDB(t)
			id, err := BookAndAudit(context.Background(), db, bookingFixture(), actor)
			if err == nil || id != 0 {
				t.Fatal("failure swallowed", id, err)
			}
			if countRows(t, db, "bookings") != 0 || countRows(t, db, "audit") != 0 {
				t.Fatal("partial state")
			}
		})
	}
}
