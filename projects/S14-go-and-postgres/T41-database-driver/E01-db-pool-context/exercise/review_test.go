//go:build integration

package main

import (
	"context"
	"os"
	"testing"
)

func TestZeroIdlePool(t *testing.T) {
	db, e := OpenDB(context.Background(), "pgx", os.Getenv("EDUTEC_TEST_DSN"), 2, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if db.Stats().Idle != 0 {
		t.Fatalf("got idle %d want zero", db.Stats().Idle)
	}
}
