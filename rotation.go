package roombook

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"strconv"
	"sync/atomic"
	"time"
)

var (
	ErrRefreshInvalid = errors.New("refresh token is not valid")
	ErrRefreshReuse   = errors.New("refresh token was already used")
	ErrIssueFailed    = errors.New("token issue failed")
)

func NewToken() (string, error) {
	b := make([]byte, 32)
	_, e := rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b), e
}
func DigestToken(s string) string {
	h := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

type RefreshRecord struct {
	Digest, UserID, SessionID, Family, Parent string
	Expires                                   time.Time
	Active, Rotated                           bool
}
type RefreshStore struct {
	db            *sql.DB
	now           func() time.Time
	failNextIssue atomic.Bool
}

func NewRefreshStore(db *sql.DB, now func() time.Time) *RefreshStore {
	return &RefreshStore{db: db, now: now}
}
func (s *RefreshStore) Now() time.Time       { return s.now() }
func (s *RefreshStore) FailNextIssue(b bool) { s.failNextIssue.Store(b) }

type RotationTx struct {
	store *RefreshStore
	tx    *sql.Tx
	err   error
}

func (s *RefreshStore) Run(fn func(*RotationTx) error) error {
	tx, e := s.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	r := &RotationTx{store: s, tx: tx}
	e = fn(r)
	if r.err != nil {
		return r.err
	}
	if e != nil && !errors.Is(e, ErrRefreshReuse) {
		return e
	}
	if ce := tx.Commit(); ce != nil {
		return ce
	}
	return e
}

const refreshColumns = "digest,user_id,session_id,family,parent,expires,active,rotated"

func scanRefresh(row interface{ Scan(...any) error }) (RefreshRecord, error) {
	var r RefreshRecord
	e := row.Scan(&r.Digest, &r.UserID, &r.SessionID, &r.Family, &r.Parent, &r.Expires, &r.Active, &r.Rotated)
	return r, e
}
func (t *RotationTx) Find(d string) (RefreshRecord, bool) {
	r, e := scanRefresh(t.tx.QueryRow("SELECT "+refreshColumns+" FROM refresh WHERE digest=$1", d))
	if errors.Is(e, sql.ErrNoRows) {
		return r, false
	}
	if e != nil {
		t.err = e
		return r, false
	}
	var active bool
	e = t.tx.QueryRow("SELECT active FROM families WHERE id=$1 FOR UPDATE", r.Family).Scan(&active)
	if e != nil {
		t.err = e
		return r, false
	}
	r, e = scanRefresh(t.tx.QueryRow("SELECT "+refreshColumns+" FROM refresh WHERE digest=$1", d))
	if e != nil {
		t.err = e
		return r, false
	}
	r.Active = r.Active && active
	return r, true
}
func (t *RotationTx) Save(r RefreshRecord) {
	_, e := t.tx.Exec("UPDATE refresh SET active=$2,rotated=$3 WHERE digest=$1", r.Digest, r.Active, r.Rotated)
	if e != nil {
		t.err = e
	}
}
func (t *RotationTx) Issue(user, sid, family, parent string, ttl time.Duration) (RefreshRecord, string, error) {
	if t.store.failNextIssue.Swap(false) {
		return RefreshRecord{}, "", ErrIssueFailed
	}
	raw, e := NewToken()
	if e != nil {
		return RefreshRecord{}, "", e
	}
	_, e = t.tx.Exec("INSERT INTO families(id,user_id,session_id) VALUES($1,$2,$3) ON CONFLICT(id) DO NOTHING", family, user, sid)
	if e != nil {
		return RefreshRecord{}, "", e
	}
	var active bool
	var owner, session string
	e = t.tx.QueryRow("SELECT active,user_id,session_id FROM families WHERE id=$1 FOR UPDATE", family).Scan(&active, &owner, &session)
	if e != nil {
		return RefreshRecord{}, "", e
	}
	if !active || owner != user || session != sid {
		return RefreshRecord{}, "", ErrRefreshInvalid
	}
	var familyDeadline sql.NullTime
	if e = t.tx.QueryRow("SELECT MIN(expires) FROM refresh WHERE family=$1", family).Scan(&familyDeadline); e != nil {
		return RefreshRecord{}, "", e
	}
	expires := t.store.Now().Add(ttl)
	maximum := t.store.Now().Add(7 * 24 * time.Hour)
	if maximum.Before(expires) {
		expires = maximum
	}
	if familyDeadline.Valid && familyDeadline.Time.Before(expires) {
		expires = familyDeadline.Time
	}
	r := RefreshRecord{Digest: DigestToken(raw), UserID: user, SessionID: sid, Family: family, Parent: parent, Expires: expires, Active: true}
	_, e = t.tx.Exec("INSERT INTO refresh("+refreshColumns+") VALUES($1,$2,$3,$4,$5,$6,$7,$8)", r.Digest, user, sid, family, parent, r.Expires, true, false)
	return r, raw, e
}
func (t *RotationTx) RevokeFamily(f string) int {
	_, e := t.tx.Exec("UPDATE families SET active=false WHERE id=$1", f)
	if e != nil {
		t.err = e
		return 0
	}
	r, e := t.tx.Exec("UPDATE refresh SET active=false WHERE family=$1", f)
	if e != nil {
		t.err = e
		return 0
	}
	n, _ := r.RowsAffected()
	return int(n)
}
func (t *RotationTx) Count() int {
	var n int
	if e := t.tx.QueryRow("SELECT count(*) FROM refresh").Scan(&n); e != nil {
		t.err = e
	}
	return n
}
func (s *RefreshStore) Find(d string) (RefreshRecord, bool) {
	r, e := scanRefresh(s.db.QueryRow("SELECT "+refreshColumns+" FROM refresh WHERE digest=$1", d))
	return r, e == nil
}
func (s *RefreshStore) Count() int {
	var n int
	s.db.QueryRow("SELECT count(*) FROM refresh").Scan(&n)
	return n
}
func (s *RefreshStore) CountActive() int {
	var n int
	s.db.QueryRow("SELECT count(*) FROM refresh WHERE active").Scan(&n)
	return n
}
func (s *RefreshStore) AcceptsAccessToken(sid string) bool {
	var ok bool
	e := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM families f JOIN refresh r ON r.family=f.id WHERE f.session_id=$1 AND f.active AND r.active AND r.expires>$2)", sid, s.Now()).Scan(&ok)
	return e == nil && ok
}

func PositiveUserID(value string) bool {
	id, e := strconv.ParseInt(value, 10, 64)
	return e == nil && id > 0 && strconv.FormatInt(id, 10) == value
}
