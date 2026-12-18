package roombook

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const (
	allowedOrigin   = "https://roombook.test"
	foreignOrigin   = "https://evil.test"
	lessonCSRFToken = "csrf-token-value-1"
)

func TestCORSUsesExactAllowedOrigin(t *testing.T) {
	allowlist := []string{allowedOrigin}

	headers, err := CORSHeaders(allowlist, allowedOrigin)
	if err != nil {
		t.Fatalf("allowed origin: got error %v, want nil", err)
	}
	if got := headers["Access-Control-Allow-Origin"]; got != allowedOrigin {
		t.Errorf("Access-Control-Allow-Origin = %q, want the exact origin %q", got, allowedOrigin)
	}
	if got := headers["Access-Control-Allow-Credentials"]; got != "true" {
		t.Errorf("Access-Control-Allow-Credentials = %q, want \"true\"", got)
	}
	if !strings.Contains(headers["Vary"], "Origin") {
		t.Errorf("Vary = %q, want it to list Origin", headers["Vary"])
	}

	denied, err := CORSHeaders(allowlist, foreignOrigin)
	if !errors.Is(err, ErrOriginNotAllowed) {
		t.Errorf("unknown origin: error = %v, want ErrOriginNotAllowed", err)
	}
	if len(denied) != 0 {
		t.Errorf("unknown origin returned headers %+v, want none", denied)
	}
	if err != nil && err.Error() != ErrOriginNotAllowed.Error() {
		t.Errorf("unknown origin error text = %q, want the shared answer %q", err.Error(), ErrOriginNotAllowed.Error())
	}

	empty, err := CORSHeaders(allowlist, "")
	if err != nil {
		t.Errorf("same-origin request: got error %v, want nil", err)
	}
	if _, ok := empty["Access-Control-Allow-Origin"]; ok {
		t.Errorf("same-origin request returned %v, want no Access-Control-Allow-Origin", empty)
	}

	none, err := CORSHeaders([]string{}, allowedOrigin)
	if !errors.Is(err, ErrOriginNotAllowed) {
		t.Errorf("origin with an empty allowlist: error = %v, want ErrOriginNotAllowed", err)
	}
	if len(none) != 0 {
		t.Errorf("origin with an empty allowlist returned headers %+v, want none", none)
	}
}

func newCSRFStore(t *testing.T) *CSRFStore {
	t.Helper()
	store := NewCSRFStore(openTestDB(t))
	for _, session := range []struct {
		id, userID, token string
		active            bool
	}{
		{id: "s-1", userID: "host-1", token: lessonCSRFToken, active: true},
		{id: "s-2", userID: "host-2", token: lessonCSRFToken, active: false},
	} {
		if e := store.Add(session.id, session.userID, session.token, session.active); e != nil {
			t.Fatal("[EDUTEC_FIXTURE_FAILURE]", e)
		}
	}
	return store
}

func TestCrossSiteRefreshRequiresCSRFHeader(t *testing.T) {
	store := newCSRFStore(t)
	if err := CheckCSRF(store, "s-1", lessonCSRFToken, lessonCSRFToken); err != nil {
		t.Fatalf("matching cookie and header: got error %v, want nil", err)
	}

	rejections := []struct {
		name      string
		sessionID string
		cookie    string
		header    string
	}{
		{name: "cross-site post without the csrf header", sessionID: "s-1", cookie: lessonCSRFToken, header: ""},
		{name: "header does not match the cookie", sessionID: "s-1", cookie: lessonCSRFToken, header: "another-token"},
		{name: "cookie is missing", sessionID: "s-1", cookie: "", header: lessonCSRFToken},
		{name: "session id is missing", sessionID: "", cookie: lessonCSRFToken, header: lessonCSRFToken},
		{name: "session was revoked", sessionID: "s-2", cookie: lessonCSRFToken, header: lessonCSRFToken},
		{name: "unknown session id", sessionID: "s-404", cookie: lessonCSRFToken, header: lessonCSRFToken},
		{name: "everything is missing", sessionID: "", cookie: "", header: ""},
	}

	for _, rejection := range rejections {
		err := CheckCSRF(store, rejection.sessionID, rejection.cookie, rejection.header)
		if !errors.Is(err, ErrCSRFToken) {
			t.Errorf("%s: error = %v, want ErrCSRFToken", rejection.name, err)
		}
		if err != nil && err.Error() != ErrCSRFToken.Error() {
			t.Errorf("%s: error text = %q, want the shared answer %q", rejection.name, err.Error(), ErrCSRFToken.Error())
		}
		if err != nil && strings.Contains(err.Error(), lessonCSRFToken) {
			t.Errorf("%s: error text %q leaks the csrf token", rejection.name, err.Error())
		}
	}
}

func TestRateLimitUsesInjectedClock(t *testing.T) {
	start := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	limiter := NewLimiter(3, time.Minute, start)

	for call := 1; call <= 3; call++ {
		if !Allow(limiter, start) {
			t.Fatalf("call %d at the start time was rejected, want it allowed", call)
		}
	}
	if Allow(limiter, start) {
		t.Errorf("call 4 at the start time was allowed, want the capacity of 3 to be exhausted")
	}
	if Allow(limiter, start.Add(30*time.Second)) {
		t.Errorf("call half a minute later was allowed, want a full refill period before the next token")
	}
	if !Allow(limiter, start.Add(time.Minute)) {
		t.Errorf("call one minute later was rejected, want one refilled token")
	}
	if Allow(limiter, start.Add(time.Minute)) {
		t.Errorf("the second call one minute later was allowed, want only one refilled token")
	}

	late := start.Add(10 * time.Minute)
	for call := 1; call <= 3; call++ {
		if !Allow(limiter, late) {
			t.Fatalf("call %d after ten minutes was rejected, want the bucket capped at 3", call)
		}
	}
	if Allow(limiter, late) {
		t.Errorf("call after ten minutes exceeded the cap, want at most 3 tokens accumulated")
	}
	if Allow(limiter, start) {
		t.Errorf("a call with an earlier time than the last one was allowed, want no tokens from a clock that went back")
	}
}
