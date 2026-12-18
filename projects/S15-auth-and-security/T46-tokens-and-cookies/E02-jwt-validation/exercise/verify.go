package roombook

import "time"

func VerifyToken(raw string, key []byte, now time.Time, s *SessionStore) (Claims, error) {
	return Claims{}, ErrTokenInvalid
}
