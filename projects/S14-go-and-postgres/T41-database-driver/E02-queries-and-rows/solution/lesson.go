package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

type Room struct {
	ID         int64
	Name       string
	Capacity   int
	PriceCents int64
}

var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid input")
var ErrConflict = errors.New("conflict")

type Filter struct {
	Q             string
	MinCapacity   int
	Sort          string
	Limit, Offset int
}

func FindRoom(ctx context.Context, db *sql.DB, id int64) (Room, error) {
	var r Room
	err := db.QueryRowContext(ctx, "SELECT id,name,capacity,price_cents FROM rooms WHERE id=$1", id).Scan(&r.ID, &r.Name, &r.Capacity, &r.PriceCents)
	if errors.Is(err, sql.ErrNoRows) {
		return Room{}, ErrNotFound
	}
	return r, err
}
func ListRooms(ctx context.Context, db *sql.DB, f Filter) ([]Room, int, error) {
	if f.Limit == 0 {
		f.Limit = 20
	}
	if f.MinCapacity == 0 {
		f.MinCapacity = 1
	}
	if f.Sort == "" {
		f.Sort = "name"
	}
	if f.Limit < 1 || f.Limit > 50 || f.Offset < 0 || f.MinCapacity < 1 || f.MinCapacity > 1000 || (f.Sort != "name" && f.Sort != "price") {
		return nil, 0, ErrInvalid
	}
	q := strings.ToLower(strings.TrimSpace(f.Q))
	where := " FROM rooms WHERE strpos(name_key,$1)>0 AND capacity >= $2"
	var total int
	if err := db.QueryRowContext(ctx, "SELECT count(*)"+where, q, f.MinCapacity).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := "name_key COLLATE \"C\",id"
	if f.Sort == "price" {
		order = "price_cents,id"
	}
	rows, err := db.QueryContext(ctx, "SELECT id,name,capacity,price_cents"+where+" ORDER BY "+order+" LIMIT $3 OFFSET $4", q, f.MinCapacity, f.Limit, f.Offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]Room, 0)
	for rows.Next() {
		var r Room
		if err = rows.Scan(&r.ID, &r.Name, &r.Capacity, &r.PriceCents); err != nil {
			return nil, 0, err
		}
		out = append(out, r)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}
