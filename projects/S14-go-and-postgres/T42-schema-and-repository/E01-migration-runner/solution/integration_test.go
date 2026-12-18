//go:build integration

package main

import (
	"context"
	"sync"
	"testing"
)

func TestMigrationOnceAndDrift(t *testing.T) {
	db := testDB(t)
	files := []Migration{{2, "ALTER TABLE sample ADD COLUMN name text"}, {1, "CREATE TABLE sample(id integer)"}}
	if err := ApplyMigrations(context.Background(), db, files); err != nil {
		t.Fatal(err)
	}
	if err := ApplyMigrations(context.Background(), db, files); err != nil {
		t.Fatal("repeated", err)
	}
	if countRows(t, db, "schema_migrations") != 2 {
		t.Fatal("versions")
	}
	files[1].SQL = "CREATE TABLE sample(id bigint)"
	if err := ApplyMigrations(context.Background(), db, files); err == nil {
		t.Fatal("drift accepted")
	}
}
func TestTwoMigrationOwners(t *testing.T) {
	db := testDB(t)
	files := []Migration{{1, "CREATE TABLE once_only(id integer)"}}
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if err := ApplyMigrations(context.Background(), db, files); err != nil {
				t.Error(err)
			}
		}()
	}
	close(start)
	wg.Wait()
	if countRows(t, db, "schema_migrations") != 1 {
		t.Fatal("applied twice")
	}
}
func TestDuplicateVersions(t *testing.T) {
	if _, err := PlanMigrations(nil, []Migration{{1, "SELECT 1"}, {1, "SELECT 2"}}); err == nil {
		t.Fatal("duplicate version accepted")
	}
}
