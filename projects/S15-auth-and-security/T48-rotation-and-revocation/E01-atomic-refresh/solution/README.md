# Exchanging a refresh token exactly once

Editable files: `rotate.go`. Other sources, dependencies and schema are supplied and immutable.

1. Inside store.Run call tx.Find(DigestToken(raw)); it locks the common family row and rereads the parent.

2. Handle Rotated first: tx.RevokeFamily and ErrRefreshReuse. Run commits this revocation despite the domain rejection. Unknown, inactive and expired records return ErrRefreshInvalid.

3. Save parent.Rotated and call tx.Issue(parent.UserID, parent.SessionID, parent.Family, parent.Digest, ttl). Any issuance or SQL failure rolls back both writes. Return zero outputs on Run error; child-first within the same transaction is also valid.

From S15 run `node verify-postgres-s15.mjs S15-T48-E01`. The fixture supplies trusted-tests and schema.sql, uses the .local offline cache, PostgreSQL and -race. It checks build, vet, formatting, the reference, starter, semantic negative variants and a valid alternative. Plain go test in the solution folder without the fixture is not this verification.
