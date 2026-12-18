# Verify a password and answer one way

Implement `Authenticate` in `login.go` so that:

1. verification always goes through `CompareHashAndPassword`, including for a login that does not exist —
   use the provided `DummyHash` record of the same cost for that case;
2. an unknown login and a wrong password return the same error: `ErrInvalidCredentials`, with the same text;
3. the error text contains neither the password nor the stored record.

Run the checks with `go test ./...`. Do not edit `store.go`, `hash.go`, `session.go`, `register.go` or `go.mod`.
