package roombook

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"errors"
	"hash"
	"strings"
	"testing"
	"time"
)

const lessonSigningKey = "test-only-signing-key-with-32-byte-minimum"

func encodePartOrFatal(t *testing.T, value any) string {
	t.Helper()
	body, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal %v: %v", value, err)
	}
	return base64.RawURLEncoding.EncodeToString(body)
}

func signWithHeader(t *testing.T, key []byte, header map[string]string, claims Claims, hashFunc func() hash.Hash) string {
	t.Helper()
	signed := encodePartOrFatal(t, header) + "." + encodePartOrFatal(t, claims)
	mac := hmac.New(hashFunc, key)
	mac.Write([]byte(signed))
	return signed + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func TestJWTValidationMatrix(t *testing.T) {
	base := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	now := base
	sessions := NewSessionStore(openTestDB(t), func() time.Time { return now })
	sessions.SaveFamily(Session{
		ID:      "session-1",
		UserID:  "1",
		Digest:  DigestToken("raw-token-1"),
		Expires: base.Add(30 * time.Minute),
		Active:  true,
	})
	key := []byte(lessonSigningKey)
	claims := Claims{
		Subject:  "1",
		Session:  "session-1",
		Issuer:   TokenIssuer,
		Audience: TokenAudience,
		IssuedAt: base.Unix(),
		Expires:  base.Add(15 * time.Minute).Unix(),
	}

	valid, err := SignToken(key, claims)
	if err != nil {
		t.Fatalf("sign a valid token: got error %v, want nil", err)
	}
	parsed, err := VerifyToken(valid, key, base, sessions)
	if err != nil {
		t.Fatalf("verify a valid token: got error %v, want nil", err)
	}
	if parsed.Subject != "1" || parsed.Session != "session-1" {
		t.Errorf("verified claims = %+v, want the issued subject and session", parsed)
	}

	parts := strings.Split(valid, ".")
	body, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode the valid payload: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("unmarshal the valid payload: %v", err)
	}
	payload["sub"] = "2"
	tampered := parts[0] + "." + encodePartOrFatal(t, payload) + "." + parts[2]

	expired := claims
	expired.Expires = base.Add(-time.Minute).Unix()
	expiredToken, err := SignToken(key, expired)
	if err != nil {
		t.Fatalf("sign an expired token: %v", err)
	}
	wrongIssuer := claims
	wrongIssuer.Issuer = "other.service"
	wrongAudience := claims
	wrongAudience.Audience = "other-audience"
	foreignSubject := claims
	foreignSubject.Subject = "2"
	unknownSession := claims
	unknownSession.Session = "session-404"

	rejections := []struct {
		name  string
		token string
	}{
		{name: "tampered payload", token: tampered},
		{name: "unsigned alg none", token: signWithHeader(t, key, map[string]string{"alg": "none", "typ": "JWT"}, claims, sha256.New)},
		{name: "empty signature", token: parts[0] + "." + parts[1] + "."},
		{name: "missing signature part", token: parts[0] + "." + parts[1]},
		{name: "alg hs512 signature", token: signWithHeader(t, key, map[string]string{"alg": "HS512", "typ": "JWT"}, claims, sha512.New)},
		{name: "wrong signing key", token: func() string {
			token, err := SignToken([]byte("another-test-only-key-with-at-least-32-bytes"), claims)
			if err != nil {
				t.Fatalf("sign: %v", err)
			}
			return token
		}()},
		{name: "expired token", token: expiredToken},
		{name: "wrong issuer", token: func() string {
			token, err := SignToken(key, wrongIssuer)
			if err != nil {
				t.Fatalf("sign: %v", err)
			}
			return token
		}()},
		{name: "wrong audience", token: func() string {
			token, err := SignToken(key, wrongAudience)
			if err != nil {
				t.Fatalf("sign: %v", err)
			}
			return token
		}()},
		{name: "subject does not own the session", token: func() string {
			token, err := SignToken(key, foreignSubject)
			if err != nil {
				t.Fatalf("sign: %v", err)
			}
			return token
		}()},
		{name: "unknown session id", token: func() string {
			token, err := SignToken(key, unknownSession)
			if err != nil {
				t.Fatalf("sign: %v", err)
			}
			return token
		}()},
		{name: "empty token", token: ""},
	}

	for _, rejection := range rejections {
		session, err := VerifyToken(rejection.token, key, base, sessions)
		if !errors.Is(err, ErrTokenInvalid) {
			t.Errorf("%s: error = %v, want ErrTokenInvalid", rejection.name, err)
		}
		if session.Subject != "" || session.Session != "" {
			t.Errorf("%s: claims = %+v, want the zero claims on rejection", rejection.name, session)
		}
		if err != nil && err.Error() != ErrTokenInvalid.Error() {
			t.Errorf("%s: error text = %q, want the shared answer %q", rejection.name, err.Error(), ErrTokenInvalid.Error())
		}
		if err != nil && strings.Contains(err.Error(), lessonSigningKey) {
			t.Errorf("%s: error text %q leaks the signing key", rejection.name, err.Error())
		}
	}

	if _, err := VerifyToken(valid, key, base, sessions); err != nil {
		t.Fatalf("token before revocation: got error %v, want nil", err)
	}
	sessions.DeactivateByID("session-1")
	revoked, err := VerifyToken(valid, key, base, sessions)
	if !errors.Is(err, ErrTokenInvalid) {
		t.Errorf("revoked session error = %v, want ErrTokenInvalid", err)
	}
	if revoked.Subject != "" {
		t.Errorf("revoked session returned claims %+v, want the zero claims", revoked)
	}

	revokedBeforeExpiry := base.Add(20 * time.Minute)
	if _, err := VerifyToken(valid, key, revokedBeforeExpiry, sessions); !errors.Is(err, ErrTokenInvalid) {
		t.Errorf("revoked token inside its validity window: error = %v, want ErrTokenInvalid", err)
	}
}
