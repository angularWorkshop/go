//go:build integration

package main

import (
	"context"
	"testing"
)

func TestIterationFailureIsNotPartialSuccess(t *testing.T) {
	db := testDB(t)
	mustExec(t, db, "ALTER TABLE rooms RENAME TO rooms_raw;CREATE FUNCTION fail_name(n text,i bigint) RETURNS text LANGUAGE plpgsql STABLE AS $$ BEGIN IF i=2 THEN RAISE EXCEPTION 'terminal read fixture';END IF;RETURN n;END $$;CREATE VIEW rooms AS SELECT id,fail_name(name,id) AS name,name_key,capacity,price_cents FROM rooms_raw")
	items, _, e := ListRooms(context.Background(), db, Filter{})
	if e == nil || len(items) > 0 {
		t.Fatalf("got items %v err %v want read failure and no partial result", items, e)
	}
}
