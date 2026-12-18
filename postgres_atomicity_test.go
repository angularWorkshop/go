package roombook

import (
	"database/sql"
	"errors"
	"os"
	"sync"
	"testing"
	"time"
)

func TestRealTransactionRollback(t *testing.T) {
	db := openTestDB(t)
	s := NewRefreshStore(db, func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) })
	var seed RefreshRecord
	var raw string
	if e := s.Run(func(tx *RotationTx) error {
		var e error
		seed, raw, e = tx.Issue("u", "sid", "f", "", time.Hour)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	sentinel := errors.New("rollback")
	if e := s.Run(func(tx *RotationTx) error {
		r, ok := tx.Find(seed.Digest)
		if !ok {
			t.Fatal("seed missing")
		}
		r.Rotated = true
		tx.Save(r)
		if _, _, e := tx.Issue("u", "sid", "f", r.Digest, time.Hour); e != nil {
			return e
		}
		return sentinel
	}); !errors.Is(e, sentinel) {
		t.Fatal(e)
	}
	r, _ := s.Find(seed.Digest)
	if r.Rotated || s.Count() != 1 {
		t.Fatal("writes survived SQL rollback")
	}
	if _, _, e := Rotate(s, raw, time.Hour); e != nil {
		t.Fatal(e)
	}
}
func TestConcurrentRefreshAcrossPools(t *testing.T) {
	db := openTestDB(t)
	now := func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }
	a := NewRefreshStore(db, now)
	var schema string
	if e := db.QueryRow("SELECT current_schema()").Scan(&schema); e != nil {
		t.Fatal(e)
	}
	other, e := sql.Open("postgres", os.Getenv("EDUTEC_TEST_DSN")+" search_path="+schema)
	if e != nil {
		t.Fatal(e)
	}
	other.SetMaxOpenConns(8)
	t.Cleanup(func() {
		if e := other.Close(); e != nil {
			t.Error(e)
		}
	})
	b := NewRefreshStore(other, now)
	var raw string
	if e := a.Run(func(tx *RotationTx) error {
		var e error
		_, raw, e = tx.Issue("u", "sid", "f", "", time.Hour)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for _, s := range []*RefreshStore{a, b} {
		wg.Add(1)
		go func(s *RefreshStore) { defer wg.Done(); <-start; _, _, e := Rotate(s, raw, time.Hour); errs <- e }(s)
	}
	close(start)
	wg.Wait()
	close(errs)
	success, reuse := 0, 0
	for e := range errs {
		if e == nil {
			success++
		} else if errors.Is(e, ErrRefreshReuse) {
			reuse++
		} else {
			t.Fatal(e)
		}
	}
	if success != 1 || reuse != 1 || a.Count() != 2 || a.CountActive() != 0 {
		t.Fatal("not serialized on family row", success, reuse, a.Count(), a.CountActive())
	}
}
