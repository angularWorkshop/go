//go:build integration

package main

import (
	"context"
	"database/sql"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestRepositoryIndependentProcess(t *testing.T) {
	db := testDB(t)
	repo := &PostgresRoomRepository{DB: db}
	room, e := repo.Create(context.Background(), Room{Name: "Process owned", Capacity: 2, PriceCents: 1234})
	if e != nil || room.ID <= 0 {
		t.Fatal(room, e)
	}
	var schema string
	if e = db.QueryRow("SELECT current_schema()").Scan(&schema); e != nil {
		t.Fatal(e)
	}
	if e = db.Close(); e != nil {
		t.Fatal(e)
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestRepositoryChildRead$", "-test.count=1", "-test.v")
	cmd.Env = append(os.Environ(), "EDUTEC_REPOSITORY_CHILD_SCHEMA="+schema)
	output, e := cmd.CombinedOutput()
	if e != nil || !strings.Contains(string(output), "child-read-persisted-room") {
		t.Fatalf("independent process failed: %v %s", e, output)
	}
}
func TestRepositoryChildRead(t *testing.T) {
	schema := os.Getenv("EDUTEC_REPOSITORY_CHILD_SCHEMA")
	if schema == "" {
		return
	}
	if !strings.HasPrefix(schema, "fixture_") || strings.ContainsAny(schema, " ;'") {
		t.Fatal("invalid private fixture schema")
	}
	db, e := sql.Open("pgx", os.Getenv("EDUTEC_TEST_DSN")+" search_path="+schema)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var name string
	var price int64
	if e = db.QueryRow("SELECT name,price_cents FROM rooms WHERE name_key=$1", "process owned").Scan(&name, &price); e != nil || name != "Process owned" || price != 1234 {
		t.Fatal(name, price, e)
	}
	t.Log("child-read-persisted-room")
}
