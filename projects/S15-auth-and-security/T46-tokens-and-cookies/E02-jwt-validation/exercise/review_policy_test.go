package roombook

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

func policyFixture(t *testing.T) (time.Time, Claims, *SessionStore) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	claims := Claims{Subject: "1", Session: "session-1", Issuer: TokenIssuer, Audience: TokenAudience, IssuedAt: now.Unix(), Expires: now.Add(time.Hour).Unix()}
	store := NewSessionStore(openTestDB(t), func() time.Time { return now })
	if e := store.SaveFamily(Session{ID: "session-1", UserID: "1", Digest: "digest-1", Expires: now.Add(2 * time.Hour), Active: true}); e != nil {
		t.Fatal(e)
	}
	return now, claims, store
}
func TestExpiredSessionCannotUseFreshJWT(t *testing.T) {
	for _, age := range []time.Duration{0, -time.Second} {
		now, claims, store := policyFixture(t)
		store.Save(Session{ID: "session-1", UserID: "1", Digest: "digest-1", Expires: now.Add(age), Active: true})
		token, e := SignToken([]byte(lessonSigningKey), claims)
		if e != nil {
			t.Fatal(e)
		}
		if _, e := VerifyToken(token, []byte(lessonSigningKey), now, store); !errors.Is(e, ErrTokenInvalid) {
			t.Fatal("expired session accepted a fresh JWT")
		}
	}
}
func TestJWTConfigurationFailsClosed(t *testing.T) {
	now, claims, store := policyFixture(t)
	weak := []byte("tiny")
	token := signWithHeader(t, weak, map[string]string{"alg": "HS256", "typ": "JWT"}, claims, sha256.New)
	if _, e := VerifyToken(token, weak, now, store); !errors.Is(e, ErrTokenInvalid) {
		t.Fatal("weak configured key accepted")
	}
	if _, e := SignToken(nil, claims); e == nil {
		t.Fatal("empty signing key accepted")
	}
	token, e := SignToken([]byte(lessonSigningKey), claims)
	if e != nil {
		t.Fatal(e)
	}
	if _, e := VerifyToken(token, []byte(lessonSigningKey), now, nil); !errors.Is(e, ErrTokenInvalid) {
		t.Fatal("nil session store did not fail closed")
	}
}
func TestSessionLookupAndRevokeConcurrent(t *testing.T) {
	now, _, store := policyFixture(t)
	var group sync.WaitGroup
	group.Add(2)
	go func() {
		defer group.Done()
		for i := 0; i < 100; i++ {
			id := fmt.Sprintf("other-%d", i)
			store.Save(Session{ID: id, UserID: "other", Digest: id, Expires: now.Add(time.Hour), Active: true})
		}
	}()
	go func() {
		defer group.Done()
		for i := 0; i < 100; i++ {
			store.FindByID("session-1")
			store.DeactivateByID("session-1")
		}
	}()
	group.Wait()
	session, ok := store.FindByID("session-1")
	if !ok || session.Active {
		t.Fatal("revocation lost")
	}
}

func TestCanonicalAccessClaims(t *testing.T) {
	for _, value := range []string{"0", "-1", "not-id", "9223372036854775808"} {
		if PositiveUserID(value) {
			t.Fatal("noncanonical subject", value)
		}
	}
	if !PositiveUserID("1") {
		t.Fatal("positive subject rejected")
	}
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	c := NewAccessClaims("1", "sid", now)
	if c.Issuer != "roombook-course" || c.Audience != "roombook-api" || c.Expires-c.IssuedAt != 600 {
		t.Fatal("access policy changed", c)
	}
}
