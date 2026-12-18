package roombook

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"os"
	"sync/atomic"
	"testing"
)

var fixtureID atomic.Uint64

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("EDUTEC_TEST_DSN")
	if dsn == "" {
		t.Fatal("real isolated PostgreSQL EDUTEC_TEST_DSN required; no memory fallback")
	}
	admin, e := sql.Open("postgres", dsn)
	if e != nil {
		t.Fatal(e)
	}
	name := fmt.Sprintf("s15_%d", fixtureID.Add(1))
	if _, e = admin.Exec("CREATE SCHEMA " + name); e != nil {
		t.Fatal(e)
	}
	db, e := sql.Open("postgres", dsn+" search_path="+name)
	if e != nil {
		t.Fatal(e)
	}
	db.SetMaxOpenConns(8)
	ddl, e := os.ReadFile("schema.sql")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(string(ddl)); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Close(); admin.Exec("DROP SCHEMA " + name + " CASCADE"); admin.Close() })
	return db
}
func TestPostgresRequired(t *testing.T) {
	db := openTestDB(t)
	var v string
	if e := db.QueryRow("SELECT version()").Scan(&v); e != nil || v == "" {
		t.Fatal(v, e)
	}
}
