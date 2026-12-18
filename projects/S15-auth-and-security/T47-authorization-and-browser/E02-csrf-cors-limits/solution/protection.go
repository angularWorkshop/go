package roombook

import (
	"crypto/subtle"
	"time"
)

func originAllowed(allowlist []string, origin string) bool {
	for _, allowed := range allowlist {
		if allowed == origin {
			return true
		}
	}
	return false
}

func CORSHeaders(allowlist []string, origin string) (map[string]string, error) {
	if origin == "" {
		return map[string]string{}, nil
	}
	if !originAllowed(allowlist, origin) {
		return nil, ErrOriginNotAllowed
	}
	return map[string]string{
		"Access-Control-Allow-Origin":      origin,
		"Access-Control-Allow-Credentials": "true",
		"Access-Control-Allow-Headers":     CSRFHeaderName,
		"Vary":                             "Origin",
	}, nil
}

func CheckCSRF(store *CSRFStore, sessionID, cookieValue, headerValue string) error {
	stored, ok := store.Token(sessionID)
	if !ok || stored == "" {
		return ErrCSRFToken
	}
	if cookieValue == "" || headerValue == "" {
		return ErrCSRFToken
	}
	if subtle.ConstantTimeCompare([]byte(cookieValue), []byte(headerValue)) != 1 {
		return ErrCSRFToken
	}
	if subtle.ConstantTimeCompare([]byte(stored), []byte(headerValue)) != 1 {
		return ErrCSRFToken
	}
	return nil
}

func Allow(l *Limiter, at time.Time) bool {
	elapsed := at.Sub(l.Last)
	if elapsed > 0 {
		l.Tokens += elapsed.Seconds() / l.Refill.Seconds()
		if l.Tokens > float64(l.Capacity) {
			l.Tokens = float64(l.Capacity)
		}
		l.Last = at
	}
	if l.Tokens < 1 {
		return false
	}
	l.Tokens -= 1
	return true
}
