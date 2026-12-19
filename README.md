# Separating CORS, CSRF and rate limits

**S15-T47-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/883dd991-7f71-4f84-934c-e176f335aa8e) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-47-exercise-02-csrf-cors-limits) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-47-exercise-02-csrf-cors-limits) · [Русский](README.ru.md)

## What you will do

The three functions do different jobs: CORS declares allowed origins, the CSRF check validates the session-bound request, and the limiter controls request frequency.

## Project files

- Reference implementation: `protection.go`.
- Related files and checks: `browser.go`, `database_test.go`, `go.mod`, `protection_test.go`, `schema.sql`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference keeps the checks separate, never combines `*` with credentials, and refills using only the time passed to `Allow`.

## What to check in the result

- Echo the exact allowed origin; an unknown origin receives no permissive headers.
- Reject a missing or mismatched CSRF value.
- Check exhaustion and refill using the supplied time, without sleeps or wall-clock calls.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-47-exercise-02-csrf-cors-limits --single-branch https://github.com/angularWorkshop/go.git answer-topic-47-exercise-02-csrf-cors-limits
cd answer-topic-47-exercise-02-csrf-cors-limits
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

```sh
go version
go build ./...
go test -race -count=1 ./...
```

`-race` needs a supported Go/C toolchain with CGO enabled.

This runs only the checks shipped in this branch. It does not replace the full course checks.

[Original task notes](TASK.md)
