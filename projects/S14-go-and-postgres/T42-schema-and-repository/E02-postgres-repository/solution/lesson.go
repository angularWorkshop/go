package main

import (
	"context"
	"database/sql"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"strings"
	"sync"
	"unicode/utf8"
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

func normalize(r Room) (Room, string, error) {
	r.Name = strings.TrimSpace(r.Name)
	n := utf8.RuneCountInString(r.Name)
	if !utf8.ValidString(r.Name) || n < 1 || n > 80 || r.Capacity < 1 || r.Capacity > 1000 || r.PriceCents < 0 || r.PriceCents > 10000000 {
		return Room{}, "", ErrInvalid
	}
	return r, strings.ToLower(r.Name), nil
}
func classify(err error) error {
	var p *pgconn.PgError
	if errors.As(err, &p) {
		if p.Code == "23505" && p.ConstraintName == "rooms_name_key_unique" {
			return ErrConflict
		}
		if p.Code == "23503" && p.ConstraintName == "bookings_room_id_fkey" {
			return ErrConflict
		}
	}
	return err
}

type PostgresRoomRepository struct{ DB *sql.DB }

func (r *PostgresRoomRepository) Create(ctx context.Context, room Room) (Room, error) {
	room, key, err := normalize(room)
	if err != nil {
		return Room{}, err
	}
	err = r.DB.QueryRowContext(ctx, "INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES($1,$2,$3,$4) RETURNING id", room.Name, key, room.Capacity, room.PriceCents).Scan(&room.ID)
	return room, classify(err)
}
func (r *PostgresRoomRepository) Get(ctx context.Context, id int64) (Room, error) {
	var room Room
	err := r.DB.QueryRowContext(ctx, "SELECT id,name,capacity,price_cents FROM rooms WHERE id=$1", id).Scan(&room.ID, &room.Name, &room.Capacity, &room.PriceCents)
	if errors.Is(err, sql.ErrNoRows) {
		return Room{}, ErrNotFound
	}
	return room, err
}
func (r *PostgresRoomRepository) Delete(ctx context.Context, id int64) error {
	res, err := r.DB.ExecContext(ctx, "DELETE FROM rooms WHERE id=$1", id)
	if err != nil {
		return classify(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

type MemoryRepository struct {
	mu    sync.Mutex
	next  int64
	rooms map[int64]Room
	keys  map[string]int64
}

func NewMemory() *MemoryRepository {
	return &MemoryRepository{next: 1, rooms: map[int64]Room{}, keys: map[string]int64{}}
}
func (r *MemoryRepository) Create(ctx context.Context, room Room) (Room, error) {
	room, key, err := normalize(room)
	if err != nil {
		return Room{}, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.keys[key]; ok {
		return Room{}, ErrConflict
	}
	room.ID = r.next
	r.next++
	r.rooms[room.ID] = room
	r.keys[key] = room.ID
	return room, nil
}
func (r *MemoryRepository) Get(ctx context.Context, id int64) (Room, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.rooms[id]
	if !ok {
		return Room{}, ErrNotFound
	}
	return v, nil
}
func (r *MemoryRepository) Delete(ctx context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	v, ok := r.rooms[id]
	if !ok {
		return ErrNotFound
	}
	delete(r.rooms, id)
	delete(r.keys, strings.ToLower(v.Name))
	return nil
}
