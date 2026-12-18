package roombook

import (
	"database/sql"
	"errors"
	"github.com/lib/pq"
	"strings"
)

type User struct{ ID, Username, UsernameKey, PasswordHash string }

var (
	ErrDuplicateUsername  = errors.New("username already taken")
	ErrUnknownUser        = errors.New("unknown user")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type Store struct{ db *sql.DB }

func NewStore(db *sql.DB) *Store  { return &Store{db: db} }
func UsernameKey(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
func (s *Store) Insert(username, hash string) (User, error) {
	u := User{Username: strings.TrimSpace(username), UsernameKey: UsernameKey(username), PasswordHash: hash}
	e := s.db.QueryRow("INSERT INTO users(username,username_key,password_hash) VALUES($1,$2,$3) RETURNING id::text", u.Username, u.UsernameKey, hash).Scan(&u.ID)
	var pe *pq.Error
	if errors.As(e, &pe) && pe.Code == "23505" {
		return User{}, ErrDuplicateUsername
	}
	if e != nil {
		return User{}, e
	}
	return u, nil
}
func (s *Store) FindByUsername(name string) (User, bool) {
	var u User
	e := s.db.QueryRow("SELECT id::text,username,username_key,password_hash FROM users WHERE username_key=$1", UsernameKey(name)).Scan(&u.ID, &u.Username, &u.UsernameKey, &u.PasswordHash)
	return u, e == nil
}
func (s *Store) Count() int {
	var n int
	s.db.QueryRow("SELECT count(*) FROM users").Scan(&n)
	return n
}
