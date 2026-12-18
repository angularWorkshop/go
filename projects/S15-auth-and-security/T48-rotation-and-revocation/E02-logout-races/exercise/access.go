package roombook

import (
	jwt "github.com/golang-jwt/jwt/v5"
	"net/http"
	"strings"
	"time"
)

const accessIssuer = "roombook-course"
const accessAudience = "roombook-api"

func SignAccessToken(key []byte, user, sid string, now time.Time) (string, error) {
	if len(key) < 32 || !PositiveUserID(user) || sid == "" {
		return "", ErrRefreshInvalid
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"iss": accessIssuer, "aud": accessAudience, "sub": user, "sid": sid, "exp": now.Add(10 * time.Minute).Unix()}).SignedString(key)
}
func VerifyAccessToken(s *RefreshStore, key []byte, raw string) bool {
	if len(key) < 32 || len(raw) > 8192 {
		return false
	}
	token, e := jwt.Parse(raw, func(*jwt.Token) (any, error) { return key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(accessIssuer), jwt.WithAudience(accessAudience), jwt.WithExpirationRequired(), jwt.WithTimeFunc(s.Now))
	if e != nil || !token.Valid {
		return false
	}
	m, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}
	sub, e := m.GetSubject()
	if e != nil || !PositiveUserID(sub) {
		return false
	}
	sid, ok := m["sid"].(string)
	if !ok || sid == "" || !s.AcceptsAccessToken(sid) {
		return false
	}
	var owner bool
	e = s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM families WHERE session_id=$1 AND user_id=$2 AND active)", sid, sub).Scan(&owner)
	return e == nil && owner
}
func AccessEndpoint(s *RefreshStore, key []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a := r.Header.Get("Authorization")
		if !strings.HasPrefix(a, "Bearer ") || !VerifyAccessToken(s, key, strings.TrimPrefix(a, "Bearer ")) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(401)
			_, _ = w.Write([]byte("{\"error\":{\"code\":\"unauthorized\",\"message\":\"authentication required\"}}"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("{\"authenticated\":true}"))
	})
}
