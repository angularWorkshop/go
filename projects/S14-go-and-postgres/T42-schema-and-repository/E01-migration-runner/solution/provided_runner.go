package main

import (
	"context"
	"database/sql"
)

func ApplyMigrations(ctx context.Context, db *sql.DB, files []Migration) error {
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	// Provided adapter: one transaction owns an advisory transaction lock and all DDL.
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(746123)"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations(version integer PRIMARY KEY,checksum text NOT NULL)"); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, "SELECT version,checksum FROM schema_migrations")
	if err != nil {
		return err
	}
	applied := make(map[int]string)
	for rows.Next() {
		var v int
		var s string
		if err = rows.Scan(&v, &s); err != nil {
			rows.Close()
			return err
		}
		applied[v] = s
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	pending, err := PlanMigrations(applied, files)
	if err != nil {
		return err
	}
	for _, f := range pending {
		if _, err = tx.ExecContext(ctx, f.SQL); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO schema_migrations(version,checksum) VALUES($1,$2)", f.Version, Checksum(f.SQL)); err != nil {
			return err
		}
	}
	return tx.Commit()
}
