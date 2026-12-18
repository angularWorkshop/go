package roombook

import (
	"net/http"
	"time"
)

const SessionCookieName = "roombook_refresh"

func IssueSession(store *SessionStore, userID string, ttl time.Duration) (Session, string, error) {
	if userID == "" || ttl <= 0 {
		return Session{}, "", ErrSessionInvalid
	}
	raw, err := NewToken()
	if err != nil {
		return Session{}, "", err
	}
	session := Session{
		ID:      NewID(),
		UserID:  userID,
		Digest:  DigestToken(raw),
		Expires: store.Now().Add(ttl),
		Active:  true,
	}
	if err := store.SaveFamily(session); err != nil {
		return Session{}, "", err
	}
	return session, raw, nil
}

func SessionCookie(rawToken string, ttl time.Duration, now time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     SessionCookieName,
		Value:    rawToken,
		Path:     "/api/v1/auth",
		MaxAge:   int(ttl.Seconds()),
		Expires:  now.Add(ttl),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}
}

func CurrentSession(store *SessionStore, rawToken string) (Session, error) {
	if rawToken == "" {
		return Session{}, ErrSessionInvalid
	}
	session, ok := store.Find(DigestToken(rawToken))
	if !ok || !session.Active || !store.FamilyActive(session.ID, session.UserID) || !store.Now().Before(session.Expires) {
		return Session{}, ErrSessionInvalid
	}
	return session, nil
}
