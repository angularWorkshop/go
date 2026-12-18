# CORS, CSRF and a rate limit are three different checks

Implement three functions in `protection.go`:

1. `CORSHeaders(allowlist []string, origin string) (map[string]string, error)` — an empty origin is a
   same-origin request and needs no CORS headers; an origin outside the allowlist returns
   `ErrOriginNotAllowed` and no headers; an allowed origin gets its own exact origin back, with
   `Access-Control-Allow-Credentials: true` and `Vary: Origin`. A wildcard `*` is not allowed together with
   credentials.
2. `CheckCSRF(sessionToken, cookieValue, headerValue string) error` — all three values must be present and
   equal, compared in constant time; any mismatch returns `ErrCSRFToken` with no token in the text.
3. `Allow(l *Limiter, at time.Time) bool` — a token bucket of `Limiter.Capacity` tokens that refills one
   token per `Limiter.Refill`, capped at the capacity, driven only by the `at` argument.

Run the checks with `go test ./...`. Do not edit `browser.go`, `sessions.go`, `schema.sql` or `go.mod`.

go test requires a dedicated test PostgreSQL and schema.sql; EDUTEC_TEST_DSN must never target production. Supplied tests are visible for reproduction; the grader stages immutable copies.
