//go:build integration

package roombook

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var fixtureNumber atomic.Int64

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("EDUTEC_TEST_DSN")
	if dsn == "" {
		t.Fatal("requires isolated real PostgreSQL EDUTEC_TEST_DSN")
	}
	bootstrap, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("fixture_%d_%d", os.Getpid(), fixtureNumber.Add(1))
	if _, err = bootstrap.Exec("CREATE SCHEMA " + schema); err != nil {
		bootstrap.Close()
		t.Fatal(err)
	}
	db, err := sql.Open("pgx", dsn+" search_path="+schema)
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(8)
	t.Cleanup(func() { db.Close(); bootstrap.Exec("DROP SCHEMA " + schema + " CASCADE"); bootstrap.Close() })
	body, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err = db.ExecContext(ctx, string(body)); err != nil {
		t.Fatal(err)
	}
	return db
}
func mustExec(t *testing.T, db *sql.DB, s string) {
	t.Helper()
	if _, err := db.Exec(s); err != nil {
		t.Fatal(err)
	}
}
func countRows(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	if strings.ContainsAny(table, " ;'") {
		t.Fatal("invalid fixture table")
	}
	var n int
	if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
