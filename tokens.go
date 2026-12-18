package roombook

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strconv"
	"time"
)

const TokenBytes = 32

var ErrSessionInvalid = errors.New("session is not valid")

func NewID() string {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func NewToken() (string, error) {
	b := make([]byte, TokenBytes)
	_, e := rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b), e
}
func DigestToken(s string) string {
	h := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

type Session struct {
	ID, UserID, Digest string
	Expires            time.Time
	Active             bool
}
type SessionStore struct {
	db  *sql.DB
	now func() time.Time
}

func NewSessionStore(db *sql.DB, now func() time.Time) *SessionStore { return &SessionStore{db, now} }
func (s *SessionStore) Now() time.Time                               { return s.now() }
func (s *SessionStore) Save(v Session) error {
	_, e := s.db.Exec("INSERT INTO sessions(id,user_id,digest,expires,active) VALUES($1,$2,$3,$4,$5) ON CONFLICT(id) DO UPDATE SET user_id=excluded.user_id,digest=excluded.digest,expires=excluded.expires,active=excluded.active", v.ID, v.UserID, v.Digest, v.Expires, v.Active)
	return e
}
func (s *SessionStore) find(where, arg string) (Session, bool) {
	var v Session
	e := s.db.QueryRow("SELECT id,user_id,digest,expires,active FROM sessions WHERE "+where+"=$1", arg).Scan(&v.ID, &v.UserID, &v.Digest, &v.Expires, &v.Active)
	return v, e == nil
}
func (s *SessionStore) Find(d string) (Session, bool)      { return s.find("digest", d) }
func (s *SessionStore) FindByID(id string) (Session, bool) { return s.find("id", id) }
func (s *SessionStore) deactivate(where, arg string) bool {
	r, e := s.db.Exec("UPDATE sessions SET active=false WHERE "+where+"=$1", arg)
	if e != nil {
		return false
	}
	n, e := r.RowsAffected()
	return e == nil && n > 0
}
func (s *SessionStore) Deactivate(d string) bool      { return s.deactivate("digest", d) }
func (s *SessionStore) DeactivateByID(id string) bool { return s.deactivate("id", id) }
func (s *SessionStore) Count() int {
	var n int
	s.db.QueryRow("SELECT count(*) FROM sessions").Scan(&n)
	return n
}
func (s *SessionStore) CountActive(id string) int {
	var n int
	s.db.QueryRow("SELECT count(*) FROM sessions WHERE user_id=$1 AND active", id).Scan(&n)
	return n
}

// SaveFamily commits the session and its revocation boundary together.
func (s *SessionStore) SaveFamily(v Session) error {
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if _, e = tx.Exec("INSERT INTO sessions(id,user_id,digest,expires,active) VALUES($1,$2,$3,$4,$5)", v.ID, v.UserID, v.Digest, v.Expires, v.Active); e != nil {
		return e
	}
	if _, e = tx.Exec("INSERT INTO families(id,user_id,session_id,active) VALUES($1,$2,$1,$3)", v.ID, v.UserID, v.Active); e != nil {
		return e
	}
	return tx.Commit()
}
func (s *SessionStore) FamilyActive(id, user string) bool {
	var ok bool
	e := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM families WHERE session_id=$1 AND user_id=$2 AND active)", id, user).Scan(&ok)
	return e == nil && ok
}

func PositiveUserID(value string) bool {
	id, e := strconv.ParseInt(value, 10, 64)
	return e == nil && id > 0 && strconv.FormatInt(id, 10) == value
}
