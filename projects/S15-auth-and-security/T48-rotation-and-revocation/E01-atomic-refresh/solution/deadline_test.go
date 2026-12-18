package roombook

import (
	"testing"
	"time"
)

func TestRefreshAbsoluteFamilyDeadline(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	s := NewRefreshStore(openTestDB(t), func() time.Time { return now })
	var raw string
	var root RefreshRecord
	if e := s.Run(func(tx *RotationTx) error {
		var e error
		root, raw, e = tx.Issue("1", "absolute-sid", "absolute-family", "", 7*24*time.Hour)
		return e
	}); e != nil {
		t.Fatal(e)
	}
	if !root.Expires.Equal(now.Add(7 * 24 * time.Hour)) {
		t.Fatal("root lifetime")
	}
	now = now.Add(6 * 24 * time.Hour)
	child, token, e := Rotate(s, raw, 7*24*time.Hour)
	if e != nil {
		t.Fatal(e)
	}
	if !child.Expires.Equal(root.Expires) {
		t.Fatal("rotation extended family", child.Expires, root.Expires)
	}
	now = root.Expires
	if _, raw, e := Rotate(s, token, 7*24*time.Hour); e == nil || raw != "" {
		t.Fatal("expired absolute family accepted")
	}
	if s.AcceptsAccessToken("absolute-sid") {
		t.Fatal("access predicate survived family deadline")
	}
}
