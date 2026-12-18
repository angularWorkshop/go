//go:build integration

package main

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

func TestOpenAndOwnerClose(t *testing.T) {
	_ = testDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	db, err := OpenDB(ctx, "pgx", os.Getenv("EDUTEC_TEST_DSN"), 2, 1)
	if err != nil || db == nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = db.PingContext(ctx); err != nil {
		t.Fatal("pool closed early", err)
	}
	if db.Stats().MaxOpenConnections != 2 {
		t.Fatal("pool limits")
	}
}
func TestDeadlineAndSafeError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := OpenDB(ctx, "pgx", os.Getenv("EDUTEC_TEST_DSN"), 1, 1)
	if !errors.Is(err, ErrConnect) {
		t.Fatal(err)
	}
	_, err = OpenDB(context.Background(), "pgx", "password=fixture-not-a-secret invalid_option=1", 1, 1)
	if err == nil || strings.Contains(err.Error(), "fixture-not-a-secret") {
		t.Fatal("DSN leak", err)
	}
}
func TestInvalidPool(t *testing.T) {
	if _, err := OpenDB(context.Background(), "pgx", "", 0, 0); err == nil {
		t.Fatal("invalid limits accepted")
	}
}
