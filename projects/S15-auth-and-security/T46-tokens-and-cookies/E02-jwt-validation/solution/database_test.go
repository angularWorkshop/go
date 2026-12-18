package roombook

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	_ "github.com/lib/pq"
	"os"
	"testing"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv("EDUTEC_TEST_DSN")
	if dsn == "" {
		t.Fatal("[EDUTEC_FIXTURE_FAILURE]", "real isolated PostgreSQL EDUTEC_TEST_DSN required; no memory fallback")
	}
	admin, e := sql.Open("postgres", dsn)
	if e != nil {
		t.Fatal("[EDUTEC_FIXTURE_FAILURE]", e)
	}
	admin.SetMaxOpenConns(1)
	t.Cleanup(func() {
		if e := admin.Close(); e != nil {
			t.Error("[EDUTEC_FIXTURE_FAILURE]", e)
		}
	})
	var nonce [16]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		t.Fatal("[EDUTEC_FIXTURE_FAILURE]", e)
	}
	name := "s15_" + hex.EncodeToString(nonce[:])
	if _, e = admin.Exec("CREATE SCHEMA " + name); e != nil {
		t.Fatal("[EDUTEC_FIXTURE_FAILURE]", e)
	}
	t.Cleanup(func() {
		if _, e := admin.Exec("DROP SCHEMA " + name + " CASCADE"); e != nil {
			t.Error("[EDUTEC_FIXTURE_FAILURE]", e)
		}
	})
	db, e := sql.Open("postgres", dsn+" search_path="+name)
	if e != nil {
		t.Fatal("[EDUTEC_FIXTURE_FAILURE]", e)
	}
	db.SetMaxOpenConns(8)
	t.Cleanup(func() {
		if e := db.Close(); e != nil {
			t.Error("[EDUTEC_FIXTURE_FAILURE]", e)
		}
	})
	ddl, e := os.ReadFile("schema.sql")
	if e != nil {
		t.Fatal("[EDUTEC_FIXTURE_FAILURE]", e)
	}
	if _, e = db.Exec(string(ddl)); e != nil {
		t.Fatal("[EDUTEC_FIXTURE_FAILURE]", e)
	}
	return db
}
func TestPostgresRequired(t *testing.T) {
	db := openTestDB(t)
	var v string
	if e := db.QueryRow("SELECT version()").Scan(&v); e != nil || v == "" {
		t.Fatal("[EDUTEC_FIXTURE_FAILURE]", v, e)
	}
}
