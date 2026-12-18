# Reference solution

Each function answers one question and does not borrow logic from the others.

`CORSHeaders` answers "may this site read the response". An empty origin means the request came from the
same site, so no CORS headers are emitted. An origin outside the allowlist returns `ErrOriginNotAllowed`
and no headers at all, so the browser applies its own rule and the response carries nothing extra. An
allowed origin receives its own exact origin: echoing one origin keeps credentials usable, while `*` with
credentials is meaningless, and `Vary: Origin` tells caches that the answer depends on the requester.

`CheckCSRF` answers "did the page itself send this request". A cookie travels on its own, a custom header
does not, so requiring the header to match the cookie and the issued session token is the double-submit
rule. Empty values are rejected before any comparison, and every rejection is the same `ErrCSRFToken`.

`Allow` answers "how often is this caller asking". It reads only the `at` argument, never the wall clock,
so the whole timeline of a minute can be tested in microseconds.

go test requires a dedicated test PostgreSQL and schema.sql; EDUTEC_TEST_DSN must never target production. Supplied tests are visible for reproduction; the grader stages immutable copies.
