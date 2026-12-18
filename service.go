package roombook

import (
	"context"
	"database/sql"
	"time"
)

type Booking struct {
	RoomID, UserID int64
	Start, End     time.Time
}

func BookAndAudit(ctx context.Context, db *sql.DB, b Booking, actor int64) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, "INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES($1,$2,$3,$4,'active') RETURNING id", b.RoomID, b.UserID, b.Start.UTC(), b.End.UTC()).Scan(&id)
	if err != nil {
		return 0, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO audit(booking_id,actor_id) VALUES($1,$2)", id, actor); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}

func CancelBooking(ctx context.Context, db *sql.DB, id int64) error {
	_, e := db.ExecContext(ctx, "UPDATE bookings SET status='cancelled' WHERE id=$1", id)
	return e
}
