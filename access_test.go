package roombook

import (
	"net/http/httptest"
	"testing"
	"time"
)

func accessRequest(s *RefreshStore, key []byte, raw string) int {
	r := httptest.NewRequest("GET", "/api/v1/me", nil)
	r.Header.Set("Authorization", "Bearer "+raw)
	w := httptest.NewRecorder()
	AccessEndpoint(s, key).ServeHTTP(w, r)
	return w.Code
}
func TestSignedJWTRevocationThroughHTTP(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	s := NewRefreshStore(openTestDB(t), func() time.Time { return now })
	_, root := issueSeed(t, s, "1", "session-http", "family-http")
	issueSeed(t, s, "1", "sibling-http", "sibling-family")
	key := []byte("local-test-only-key-with-at-least-32-bytes")
	if token, e := SignAccessToken(key, "not-id", "session-http", now); e == nil || token != "" {
		t.Fatal("noncanonical subject signed")
	}
	if token, e := SignAccessToken([]byte("short"), "1", "session-http", now); e == nil || token != "" {
		t.Fatal("weak key signed")
	}
	raw, e := SignAccessToken(key, "1", "session-http", now)
	if e != nil {
		t.Fatal(e)
	}
	sibling, e := SignAccessToken(key, "1", "sibling-http", now)
	if e != nil {
		t.Fatal(e)
	}
	if accessRequest(s, key, raw) != 200 || accessRequest(s, key, sibling) != 200 {
		t.Fatal("fresh signed JWT rejected")
	}
	for _, p := range [][2]string{{"2", "session-http"}, {"1", "missing"}} {
		bad, e := SignAccessToken(key, p[0], p[1], now)
		if e != nil {
			t.Fatal(e)
		}
		if accessRequest(s, key, bad) != 401 {
			t.Fatal("sid ownership ignored")
		}
	}
	if _, _, e = Rotate(s, root, lessonTTL); e != nil {
		t.Fatal(e)
	}
	if e = SignOut(s, root); e != nil {
		t.Fatal(e)
	}
	if accessRequest(s, key, raw) != 401 {
		t.Fatal("genuinely signed JWT survived logout")
	}
	if accessRequest(s, key, sibling) != 200 {
		t.Fatal("logout revoked another session")
	}
}
