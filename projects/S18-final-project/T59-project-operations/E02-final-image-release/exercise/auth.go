package roombook

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var bytesReader = bytes.NewReader
var errAuth = errors.New("unauthorized")

func randomToken() string {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b[:])
}
func digest(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

type claims struct {
	jwt.RegisteredClaims
	SID string `json:"sid"`
}

func (a *App) access(p Principal) string {
	c := claims{RegisteredClaims: jwt.RegisteredClaims{Subject: strconv.FormatInt(p.ID, 10), ExpiresAt: jwt.NewNumericDate(time.Now().Add(10 * time.Minute)), Issuer: "roombook-course", Audience: jwt.ClaimStrings{"roombook-api"}}, SID: p.SID}
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(a.Key)
	if err != nil {
		panic(err)
	}
	return s
}
func (a *App) authenticate(r *http.Request) (Principal, error) {
	var p Principal
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, "Bearer ") {
		return p, errAuth
	}
	var c claims
	t, err := jwt.ParseWithClaims(strings.TrimPrefix(header, "Bearer "), &c, func(t *jwt.Token) (any, error) { return a.Key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer("roombook-course"), jwt.WithAudience("roombook-api"), jwt.WithStrictDecoding())
	if err != nil || !t.Valid || c.SID == "" {
		return p, errAuth
	}
	p.ID, err = strconv.ParseInt(c.Subject, 10, 64)
	p.SID = c.SID
	if err != nil || p.ID <= 0 {
		return Principal{}, errAuth
	}
	err = a.DB.QueryRowContext(r.Context(), `SELECT u.role FROM families f JOIN users u ON u.id=f.user_id WHERE f.sid=$1 AND f.user_id=$2 AND NOT f.revoked AND f.expires_at>now()`, p.SID, p.ID).Scan(&p.Role)
	if err != nil {
		return Principal{}, errAuth
	}
	return p, nil
}
func (a *App) newSession(ctx context.Context, id int64, role string) (string, string, error) {
	p := Principal{ID: id, Role: role, SID: randomToken()}
	refresh := randomToken()
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `INSERT INTO families(sid,user_id,expires_at) VALUES($1,$2,$3)`, p.SID, p.ID, time.Now().UTC().Add(7*24*time.Hour)); err != nil {
		return "", "", err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO refresh_tokens(digest,sid) VALUES($1,$2)`, digest(refresh), p.SID); err != nil {
		return "", "", err
	}
	if err = tx.Commit(); err != nil {
		return "", "", err
	}
	return a.access(p), refresh, nil
}
func (a *App) exchange(ctx context.Context, raw string, logout bool) (string, string, error) {
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", "", err
	}
	defer tx.Rollback()
	var p Principal
	var consumed, revoked bool
	var expires time.Time
	err = tx.QueryRowContext(ctx, `SELECT f.sid,f.user_id,f.expires_at,f.revoked FROM families f JOIN refresh_tokens t ON t.sid=f.sid WHERE t.digest=$1 FOR UPDATE OF f`, digest(raw)).Scan(&p.SID, &p.ID, &expires, &revoked)
	if err != nil {
		return "", "", errAuth
	}
	// Read consumed only after the family lock; a waiting exchange must see the winner's commit.
	if err = tx.QueryRowContext(ctx, `SELECT consumed FROM refresh_tokens WHERE digest=$1`, digest(raw)).Scan(&consumed); err != nil {
		return "", "", err
	}
	if logout || consumed || revoked || !expires.After(time.Now()) {
		if _, err = tx.ExecContext(ctx, `UPDATE families SET revoked=true WHERE sid=$1`, p.SID); err != nil {
			return "", "", err
		}
		if err = tx.Commit(); err != nil {
			return "", "", err
		}
		if logout {
			return "", "", nil
		}
		return "", "", errAuth
	}
	if _, err = tx.ExecContext(ctx, `UPDATE refresh_tokens SET consumed=true WHERE digest=$1`, digest(raw)); err != nil {
		return "", "", err
	}
	refresh := randomToken()
	if _, err = tx.ExecContext(ctx, `INSERT INTO refresh_tokens(digest,sid) VALUES($1,$2)`, digest(refresh), p.SID); err != nil {
		return "", "", err
	}
	if err = tx.Commit(); err != nil {
		return "", "", err
	}
	return a.access(p), refresh, nil
}
func cookies(w http.ResponseWriter, refresh string) {
	age := int((7 * 24 * time.Hour).Seconds())
	if refresh == "" {
		age = -1
	}
	http.SetCookie(w, &http.Cookie{Name: "refresh", Value: refresh, Path: "/api/v1/auth", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: age})
	http.SetCookie(w, &http.Cookie{Name: "csrf", Value: randomToken(), Path: "/api/v1/auth", Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: age})
}
func validUsername(s string) bool {
	if len(s) < 3 || len(s) > 32 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
			return false
		}
	}
	return true
}
func (a *App) credentials(w http.ResponseWriter, r *http.Request, register bool) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decode(w, r, &in) {
		return
	}
	in.Username = strings.TrimSpace(in.Username)
	if !validUsername(in.Username) || len(in.Password) < 12 || len(in.Password) > 72 {
		problem(w, 400, "invalid_credentials")
		return
	}
	var id int64
	var role, hash string
	if register {
		b, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			problem(w, 500, "internal")
			return
		}
		err = a.DB.QueryRowContext(r.Context(), `INSERT INTO users(username,username_key,password_hash) VALUES($1,$2,$3) RETURNING id`, in.Username, strings.ToLower(in.Username), string(b)).Scan(&id)
		if err != nil {
			dbProblem(w, err)
			return
		}
		reply(w, 201, map[string]any{"id": id})
		return
	}
	err := a.DB.QueryRowContext(r.Context(), `SELECT id,role,password_hash FROM users WHERE username_key=$1`, strings.ToLower(in.Username)).Scan(&id, &role, &hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
		problem(w, 401, "unauthorized")
		return
	}
	access, refresh, err := a.newSession(r.Context(), id, role)
	if err != nil {
		problem(w, 500, "internal")
		return
	}
	cookies(w, refresh)
	reply(w, 200, map[string]string{"access": access})
}

var _ = sql.ErrNoRows
