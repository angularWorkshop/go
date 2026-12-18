package roombook

import (
	"errors"
	jwt "github.com/golang-jwt/jwt/v5"
	"time"
)

const (
	TokenIssuer        = "roombook-course"
	TokenAudience      = "roombook-api"
	TokenLeewaySeconds = 0
)

var ErrTokenInvalid = errors.New("token is not valid")

type Claims struct {
	Subject  string `json:"sub"`
	Session  string `json:"sid"`
	Issuer   string `json:"iss"`
	Audience string `json:"aud"`
	IssuedAt int64  `json:"iat"`
	Expires  int64  `json:"exp"`
}

func SignToken(key []byte, c Claims) (string, error) {
	if len(key) < 32 {
		return "", ErrTokenInvalid
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": c.Subject, "sid": c.Session, "iss": c.Issuer, "aud": c.Audience, "iat": c.IssuedAt, "exp": c.Expires}).SignedString(key)
}

// NewAccessClaims is the production-policy factory; SignToken also supports deliberate invalid-claim fixtures.
func NewAccessClaims(user, sid string, now time.Time) Claims {
	return Claims{Subject: user, Session: sid, Issuer: TokenIssuer, Audience: TokenAudience, IssuedAt: now.Unix(), Expires: now.Add(10 * time.Minute).Unix()}
}
