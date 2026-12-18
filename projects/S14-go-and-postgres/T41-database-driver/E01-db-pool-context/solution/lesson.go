package main

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

var ErrConnect = errors.New("database connection unavailable")

func OpenDB(ctx context.Context, driver, dsn string, maxOpen, maxIdle int) (*sql.DB, error) {
	if maxOpen < 1 || maxIdle < 0 || maxIdle > maxOpen {
		return nil, errors.New("invalid pool limits")
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, ErrConnect
	}
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, ErrConnect
	}
	return db, nil
}
