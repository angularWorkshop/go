//go:build integration

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"testing"
)

func TestOnlyTransientSQLStates(t *testing.T) {
	for _, code := range []string{"40001", "40P01", "23505", "23503", "42601", ""} {
		e := fmt.Errorf("wrapped: %w", &pgconn.PgError{Code: code})
		want := code == "40001" || code == "40P01"
		if Retryable(e) != want {
			t.Fatalf("state %s got %v want %v", code, Retryable(e), want)
		}
	}
	if Retryable(errors.New("40001")) {
		t.Fatal("error message is not a SQLSTATE")
	}
}
func TestFailedAttemptWritesAreRolledBack(t *testing.T) {
	db := testDB(t)
	before := countRows(t, db, "rooms")
	calls := 0
	e := WithRetry(context.Background(), db, 3, 0, func(ctx context.Context, tx *sql.Tx) error {
		calls++
		if _, e := tx.ExecContext(ctx, "INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Retry state','retry state',1,1)"); e != nil {
			return e
		}
		return &pgconn.PgError{Code: "40001"}
	})
	if e == nil || calls != 3 || countRows(t, db, "rooms") != before {
		t.Fatalf("got calls %d err %v want three rolled-back attempts", calls, e)
	}
}
