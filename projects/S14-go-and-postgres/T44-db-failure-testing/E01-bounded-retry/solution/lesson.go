package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

type stateError interface{ SQLState() string }

func Retryable(err error) bool {
	var s stateError
	return errors.As(err, &s) && (s.SQLState() == "40001" || s.SQLState() == "40P01")
}
func WithRetry(ctx context.Context, db *sql.DB, attempts int, pause time.Duration, op func(context.Context, *sql.Tx) error) error {
	if attempts < 1 || pause < 0 {
		return errors.New("invalid retry limits")
	}
	var last error
	for n := 0; n < attempts; n++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		tx, err := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
		if err != nil {
			return err
		}
		err = op(ctx, tx)
		if err == nil {
			err = tx.Commit()
		} else {
			_ = tx.Rollback()
		}
		if err == nil {
			return nil
		}
		_ = tx.Rollback()
		last = err
		if !Retryable(err) {
			return err
		}
		if n+1 == attempts {
			break
		}
		timer := time.NewTimer(pause)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return ctx.Err()
		case <-timer.C:
		}
	}
	return fmt.Errorf("transaction attempts exhausted: %w", last)
}
