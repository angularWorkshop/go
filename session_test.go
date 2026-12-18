package roombook

import (
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestSessionStoresDigestAndFiniteExpiry(t *testing.T) {
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	clock := base
	store := NewSessionStore(openTestDB(t), func() time.Time { return clock })
	first, rawFirst, err := IssueSession(store, "1", 30*time.Minute)
	if err != nil {
		t.Fatalf("issue session: got error %v, want nil", err)
	}
	if rawFirst == "" {
		t.Fatalf("raw token is empty, want a token to send to the client")
	}
	if first.Digest == "" || first.Digest == rawFirst {
		t.Fatalf("stored digest = %q, want a digest of the token, not the token itself", first.Digest)
	}
	decoded, err := base64.RawURLEncoding.DecodeString(rawFirst)
	if err != nil {
		t.Fatalf("raw token %q is not base64url: %v", rawFirst, err)
	}
	if len(decoded) < TokenBytes {
		t.Fatalf("raw token carries %d random bytes, want at least %d", len(decoded), TokenBytes)
	}
	if first.UserID != "1" || !first.Active {
		t.Errorf("stored session = %+v, want the owning user and an active session", first)
	}
	if !first.Expires.Equal(base.Add(30 * time.Minute)) {
		t.Errorf("session expiry = %s, want the injected clock plus the passed ttl", first.Expires)
	}
	second, rawSecond, err := IssueSession(store, "1", 30*time.Minute)
	if err != nil {
		t.Fatalf("issue second session: got error %v, want nil", err)
	}
	if rawSecond == rawFirst {
		t.Errorf("second raw token = %q, same as the first, want fresh random bytes", rawSecond)
	}
	if !second.Expires.Equal(base.Add(30 * time.Minute)) {
		t.Errorf("second session expiry = %s, want a fresh deadline, not an extension of the first", second.Expires)
	}
	stored, ok := store.Find(first.Digest)
	if !ok {
		t.Fatalf("session is not stored under its digest %q", first.Digest)
	}
	if stored.Digest == rawFirst {
		t.Errorf("stored session keeps the raw token, want only its digest")
	}
}

func TestSessionCookieAttributes(t *testing.T) {
	ttl := 45 * time.Minute
	cookie := SessionCookie("raw-token-value", ttl, time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC))
	if cookie.Name != "roombook_refresh" {
		t.Errorf("cookie name = %q, want %q", cookie.Name, "roombook_refresh")
	}
	if cookie.Value != "raw-token-value" {
		t.Errorf("cookie value = %q, want the raw token the client received", cookie.Value)
	}
	if cookie.Domain != "" {
		t.Fatal("refresh cookie must be host-only")
	}
	if !cookie.HttpOnly {
		t.Errorf("cookie HttpOnly = false, want true so scripts cannot read the session")
	}
	if !cookie.Secure {
		t.Errorf("cookie Secure = false, want true so the token is sent only over HTTPS")
	}
	if cookie.Path != "/api/v1/auth" {
		t.Errorf("cookie Path = %q, want %q for refresh endpoints", cookie.Path, "/api/v1/auth")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("cookie SameSite = %v, want Lax under the shared course cookie policy", cookie.SameSite)
	}
	if cookie.MaxAge != int(ttl.Seconds()) {
		t.Errorf("cookie Max-Age = %d, want %d so the browser drops the session with the stored deadline", cookie.MaxAge, int(ttl.Seconds()))
	}
	if strings.Contains(cookie.String(), "\r") || strings.Contains(cookie.String(), "\n") {
		t.Errorf("cookie %q contains a line break, want a single header value", cookie.String())
	}
}

func TestCurrentSessionRejectsMissingExpiredAndInactive(t *testing.T) {
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	clock := base
	store := NewSessionStore(openTestDB(t), func() time.Time { return clock })
	session, raw, err := IssueSession(store, "2", 30*time.Minute)
	if err != nil {
		t.Fatalf("issue session: got error %v, want nil", err)
	}
	valid, err := CurrentSession(store, raw)
	if err != nil {
		t.Fatalf("current session for a fresh token: got error %v, want nil", err)
	}
	if valid.ID != session.ID || valid.UserID != "2" {
		t.Errorf("current session = %+v, want the issued session", valid)
	}

	missing, err := CurrentSession(store, "never-issued-token")
	if !errors.Is(err, ErrSessionInvalid) {
		t.Errorf("unknown token error = %v, want ErrSessionInvalid", err)
	}
	if missing.ID != "" {
		t.Errorf("unknown token returned session %+v, want the zero session", missing)
	}
	if empty, errEmpty := CurrentSession(store, ""); !errors.Is(errEmpty, ErrSessionInvalid) || empty.ID != "" {
		t.Errorf("empty token error = %v and session %+v, want ErrSessionInvalid and the zero session", errEmpty, empty)
	}

	clock = base.Add(31 * time.Minute)
	expired, err := CurrentSession(store, raw)
	if !errors.Is(err, ErrSessionInvalid) {
		t.Errorf("expired session error = %v, want ErrSessionInvalid", err)
	}
	if expired.ID != "" {
		t.Errorf("expired session returned %+v, want the zero session", expired)
	}

	clock = base.Add(time.Minute)
	if _, err := CurrentSession(store, raw); err != nil {
		t.Fatalf("session before its deadline: got error %v, want nil", err)
	}
	store.Deactivate(session.Digest)
	revoked, err := CurrentSession(store, raw)
	if !errors.Is(err, ErrSessionInvalid) {
		t.Errorf("revoked session error = %v, want ErrSessionInvalid", err)
	}
	if revoked.ID != "" {
		t.Errorf("revoked session returned %+v, want the zero session", revoked)
	}
	if strings.Contains(err.Error(), raw) {
		t.Errorf("session error %q leaks the raw token %q", err.Error(), raw)
	}
}
