//go:build integration

package main

import (
	"context"
	"database/sql"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"testing"
	"time"
)

func TestRealSQLStateBound(t *testing.T) {
	db := testDB(t)
	calls := 0
	err := WithRetry(context.Background(), db, 3, 0, func(ctx context.Context, tx *sql.Tx) error {
		calls++
		_, err := tx.ExecContext(ctx, "DO $$ BEGIN RAISE EXCEPTION 'retry fixture' USING ERRCODE='40001'; END $$")
		return err
	})
	var pe *pgconn.PgError
	if calls != 3 || !errors.As(err, &pe) || pe.Code != "40001" {
		t.Fatal(calls, err)
	}
}
func TestPermanentErrorNoRetry(t *testing.T) {
	db := testDB(t)
	calls := 0
	err := WithRetry(context.Background(), db, 5, 0, func(ctx context.Context, tx *sql.Tx) error {
		calls++
		_, err := tx.ExecContext(ctx, "INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Dup','cedar',1,0)")
		return err
	})
	if err == nil || calls != 1 {
		t.Fatal(calls, err)
	}
}
func TestContextStopsBackoff(t *testing.T) {
	db := testDB(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	err := WithRetry(ctx, db, 4, time.Hour, func(ctx context.Context, tx *sql.Tx) error { calls++; cancel(); return &pgconn.PgError{Code: "40001"} })
	if calls != 1 || !errors.Is(err, context.Canceled) {
		t.Fatal(calls, err)
	}
}
