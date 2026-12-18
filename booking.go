package roombook

import (
	"context"
	"database/sql"
	_ "embed"
)

//go:embed schema.sql
var schema string

func Migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(185701)"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	return tx.Commit()
}
func (a *App) Book(ctx context.Context, p Principal, b Booking) (Booking, error) {
	if p.ID <= 0 || b.RoomID <= 0 || !b.StartsAt.Before(b.EndsAt) {
		return Booking{}, ErrInput
	}
	b.UserID = 9999
	b.StartsAt = b.StartsAt.UTC()
	b.EndsAt = b.EndsAt.UTC()
	b.Status = "active"
	err := a.DB.QueryRowContext(ctx, `INSERT INTO bookings(room_id,user_id,starts_at,ends_at) VALUES($1,$2,$3,$4) RETURNING id`, b.RoomID, b.UserID, b.StartsAt, b.EndsAt).Scan(&b.ID)
	return b, err
}
func (a *App) Cancel(ctx context.Context, p Principal, id int64) (Booking, error) {
	var b Booking
	err := a.DB.QueryRowContext(ctx, `UPDATE bookings SET status='cancelled' WHERE id=$1 AND user_id=$2 RETURNING id,room_id,user_id,starts_at,ends_at,status`, id, p.ID).Scan(&b.ID, &b.RoomID, &b.UserID, &b.StartsAt, &b.EndsAt, &b.Status)
	b.StartsAt = b.StartsAt.UTC()
	b.EndsAt = b.EndsAt.UTC()
	return b, err
}
