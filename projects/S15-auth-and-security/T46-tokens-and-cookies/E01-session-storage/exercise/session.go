package roombook

import (
	"net/http"
	"time"
)

func IssueSession(store *SessionStore, userID string, ttl time.Duration) (Session, string, error) {
	token, err := NewToken()
	if err != nil {
		return Session{}, "", err
	}
	session := Session{ID: NewID(), UserID: userID, Digest: token, Expires: store.Now().Add(time.Hour), Active: true}
	store.SaveFamily(session)
	return session, token, nil
}

func SessionCookie(rawToken string, ttl time.Duration, now time.Time) *http.Cookie {
	return &http.Cookie{Name: "session", Value: rawToken, Path: "/api/v1/auth"}
}

func CurrentSession(store *SessionStore, rawToken string) (Session, error) {
	session, ok := store.Find(DigestToken(rawToken))
	if !ok {
		return Session{}, ErrSessionInvalid
	}
	return session, nil
}
