package roombook

import (
	jwt "github.com/golang-jwt/jwt/v5"
	"time"
)

func VerifyToken(raw string, key []byte, now time.Time, sessions *SessionStore) (Claims, error) {
	if len(key) < 32 || sessions == nil || len(raw) > 8192 {
		return Claims{}, ErrTokenInvalid
	}
	parsed, e := jwt.Parse(raw, func(t *jwt.Token) (any, error) { return key, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithIssuer(TokenIssuer), jwt.WithAudience(TokenAudience), jwt.WithExpirationRequired(), jwt.WithLeeway(TokenLeewaySeconds*time.Second), jwt.WithTimeFunc(func() time.Time { return now }))
	if e != nil || !parsed.Valid || parsed.Header["typ"] != "JWT" {
		return Claims{}, ErrTokenInvalid
	}
	m, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return Claims{}, ErrTokenInvalid
	}
	sub, _ := m.GetSubject()
	sid, _ := m["sid"].(string)
	if !PositiveUserID(sub) || sid == "" {
		return Claims{}, ErrTokenInvalid
	}
	s, ok := sessions.FindByID(sid)
	if !ok || !s.Active || s.UserID != sub || !sessions.FamilyActive(sid, sub) || !now.Before(s.Expires) {
		return Claims{}, ErrTokenInvalid
	}
	return Claims{Subject: sub, Session: sid, Issuer: TokenIssuer, Audience: TokenAudience}, nil
}
