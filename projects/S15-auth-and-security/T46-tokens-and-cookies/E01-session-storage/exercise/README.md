# Creating an opaque refresh token and a secure cookie

Generate a random token and persist only its digest; call SaveFamily and return the raw token only after commit succeeds.

Use the same clock for IssueSession and SessionCookie(raw, ttl, now); set HttpOnly, Secure, SameSite and Path /api/v1/auth.

CurrentSession also checks FamilyActive(session.ID, session.UserID); a failed family insert must not leave a session behind.

Editable files: session.go.

go test requires a dedicated test PostgreSQL and schema.sql; EDUTEC_TEST_DSN must never target production. Supplied tests are visible for reproduction; the grader stages immutable copies.
