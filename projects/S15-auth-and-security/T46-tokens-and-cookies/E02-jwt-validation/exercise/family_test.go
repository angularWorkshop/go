package roombook

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestJWTSharedFamilyEndpoint(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	s := NewSessionStore(db, func() time.Time { return now })
	if e := s.SaveFamily(Session{ID: "sid-family", UserID: "1", Digest: DigestToken("root"), Expires: now.Add(time.Hour), Active: true}); e != nil {
		t.Fatal(e)
	}
	key := []byte(lessonSigningKey)
	raw, e := SignToken(key, Claims{Subject: "1", Session: "sid-family", Issuer: TokenIssuer, Audience: TokenAudience, Expires: now.Add(time.Minute).Unix()})
	if e != nil {
		t.Fatal(e)
	}
	h := SessionEndpoint(s, key, func() time.Time { return now })
	request := func() int {
		r := httptest.NewRequest("GET", "/api/v1/me", nil)
		r.Header.Set("Authorization", "Bearer "+raw)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if n := request(); n != 200 {
		t.Fatal("fresh family", n)
	}
	if _, e = db.Exec("UPDATE families SET active=false WHERE session_id='sid-family'"); e != nil {
		t.Fatal(e)
	}
	if n := request(); n != 401 {
		t.Fatal("revoked family accepted through HTTP", n)
	}
}
