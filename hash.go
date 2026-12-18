package roombook

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
	"sync/atomic"
)

const (
	PasswordMaxBytes = 72
	HashCost         = 10
	MaxHashCost      = 12
)

var (
	ErrPasswordTooLong = errors.New("password exceeds the 72 byte limit")
	ErrMalformedHash   = errors.New("malformed password hash")
)
var compareCalls atomic.Int64

func CompareCalls() int { return int(compareCalls.Load()) }
func HashPassword(password string, cost int) (string, error) {
	if len(password) > PasswordMaxBytes {
		return "", ErrPasswordTooLong
	}
	if password == "" || cost < HashCost || cost > MaxHashCost {
		return "", ErrMalformedHash
	}
	b, e := bcrypt.GenerateFromPassword([]byte(password), cost)
	return string(b), e
}
func CompareHashAndPassword(encoded, password string) bool {
	compareCalls.Add(1)
	if len(password) > PasswordMaxBytes || len(encoded) != 60 {
		return false
	}
	cost, e := bcrypt.Cost([]byte(encoded))
	if e != nil || cost < HashCost || cost > MaxHashCost {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(encoded), []byte(password)) == nil
}
