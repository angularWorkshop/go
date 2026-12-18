package roombook

import (
	"errors"
	"time"
)

var (
	ErrOriginNotAllowed = errors.New("origin is not allowed")
	ErrCSRFToken        = errors.New("csrf token does not match")
	ErrRateLimited      = errors.New("rate limit exceeded")
)

const (
	CSRFCookieName = "roombook_csrf"
	CSRFHeaderName = "X-CSRF-Token"
	RateCapacity   = 5
	RateRefill     = time.Minute
)

type Limiter struct {
	Capacity int
	Refill   time.Duration
	Tokens   float64
	Last     time.Time
}

func NewLimiter(capacity int, refill time.Duration, at time.Time) *Limiter {
	return &Limiter{Capacity: capacity, Refill: refill, Tokens: float64(capacity), Last: at}
}
