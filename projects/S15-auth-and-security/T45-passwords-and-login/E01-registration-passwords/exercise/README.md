# Register a user without storing the password

Implement `Register` in `register.go` so that:

1. the stored record contains a random salt and a derived key, never the password text;
2. a password longer than `PasswordMaxBytes` is rejected with `ErrPasswordTooLong` instead of being shortened;
3. the same login written in another case or with extra spaces returns `ErrDuplicateUsername`.

Run the checks with `go test ./...`. Do not edit `store.go`, `hash.go` or `go.mod`.
