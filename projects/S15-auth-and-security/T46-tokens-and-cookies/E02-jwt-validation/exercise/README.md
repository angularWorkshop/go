# Validating an access JWT and its session

Use the pinned JWT library to validate the HS256 allowlist, signature, exp, issuer and audience.

Match sub to the owner of sid, validate session activity and expiry, then require FamilyActive(sid, sub).

Check the HTTP scenario: after UPDATE families SET active=false, the identical signed Bearer token must receive 401.

Editable files: verify.go.

go test requires a dedicated test PostgreSQL and schema.sql; EDUTEC_TEST_DSN must never target production. Supplied tests are visible for reproduction; the grader stages immutable copies.
