# Revoking a session during a concurrent refresh

Editable files: `revoke.go`. Other sources, dependencies and schema are supplied and immutable.

1. Inside one store.Run find DigestToken(raw); an unknown token returns ErrRefreshInvalid.

2. Call tx.RevokeFamily(record.Family), never revoke only the parent or the whole account. The same PostgreSQL family lock serializes issuance and sign-out.

3. Return the result of Run, including commit failure. Repeated known-token sign-out is idempotent; keep rows. After completion no active descendant remains; the original genuinely signed JWT must also receive HTTP 401.

From S15 run `node verify-postgres-s15.mjs S15-T48-E02`. The fixture supplies trusted-tests and schema.sql, uses the .local offline cache, PostgreSQL and -race. It checks build, vet, formatting, the reference, starter, semantic negative variants and a valid alternative. Plain go test in the solution folder without the fixture is not this verification.

### Test a genuinely signed access JWT

A boolean sid lookup alone is not a JWT test. The supplied access.go adapter therefore uses the same pinned JWT library to validate the signature, algorithm, issuer, audience and expiry before matching sub and sid to an active family. The test creates a genuinely signed token, sends it to AccessEndpoint through httptest, performs refresh and SignOut, then repeats the original HTTP request. Logout must produce 401 even while the JWT signature and expiry remain valid. Another session belonging to the same user must still receive 204. This is a local integration scenario, not a deployed public web server.
