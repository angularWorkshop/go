package roombook

import (
	"errors"
	"testing"
	"time"
)

func TestSessionFamilyAtomicity(t *testing.T) {
	db := openTestDB(t)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	s := NewSessionStore(db, func() time.Time { return now })
	sess, raw, e := IssueSession(s, "1", time.Hour)
	if e != nil {
		t.Fatal(e)
	}
	var n int
	if e = db.QueryRow("SELECT count(*) FROM families WHERE session_id=$1 AND user_id=$2 AND active", sess.ID, sess.UserID).Scan(&n); e != nil || n != 1 {
		t.Fatal("missing family", n, e)
	}
	cookie := SessionCookie(raw, time.Hour, now)
	if !cookie.Expires.Equal(sess.Expires) {
		t.Fatal("cookie and server deadline differ")
	}
	if _, e = db.Exec("UPDATE families SET active=false WHERE session_id=$1", sess.ID); e != nil {
		t.Fatal(e)
	}
	if _, e = CurrentSession(s, raw); !errors.Is(e, ErrSessionInvalid) {
		t.Fatal("revoked family accepted", e)
	}
	for _, ttl := range []time.Duration{0, -time.Second} {
		if _, raw, e := IssueSession(s, "1", ttl); e == nil || raw != "" {
			t.Fatal("invalid lifetime accepted")
		}
	}
	before := s.Count()
	if _, e = db.Exec("CREATE FUNCTION reject_family() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'fixture failure'; END $$; CREATE TRIGGER reject_family BEFORE INSERT ON families FOR EACH ROW EXECUTE FUNCTION reject_family()"); e != nil {
		t.Fatal(e)
	}
	if _, raw, e = IssueSession(s, "1", time.Hour); e == nil || raw != "" {
		t.Fatal("failure leaked a token")
	}
	if s.Count() != before {
		t.Fatal("session escaped failed family transaction")
	}
}
