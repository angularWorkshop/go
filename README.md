# Revoking a session during a concurrent refresh

**S15-T48-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/35ec8f99-e6f0-48c6-959f-8ab633173a38) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-48-exercise-02-logout-races) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-48-exercise-02-logout-races) · [Русский](README.ru.md)

## What you will do

Sign-out belongs to one session family. Its result must survive a concurrent refresh without signing the user out of unrelated sessions.

## Project files

- Reference implementation: `revoke.go`.
- Related files and checks: `access_test.go`, `database_test.go`, `deadline_test.go`, `go.mod`, `postgres_atomicity_test.go`, `revoke_test.go`, `schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference revokes the selected family within `store.Run` and returns the transaction result. Other families are unaffected.

## What to check in the result

- No active descendants remain in the affected family.
- Repeating sign-out for a known record is idempotent.
- In the integration scenario, the previous Bearer token gets `401`, while the user's other session keeps access.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-48-exercise-02-logout-races --single-branch https://github.com/angularWorkshop/go.git answer-topic-48-exercise-02-logout-races
cd answer-topic-48-exercise-02-logout-races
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
