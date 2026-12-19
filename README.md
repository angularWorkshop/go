# Creating an opaque refresh token and a secure cookie

**S15-T46-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/23e26fec-dc4f-4143-af38-9b93a115376a) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-46-exercise-01-session-storage) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-46-exercise-01-session-storage) · [Русский](README.ru.md)

## What you will do

The token sent to the client and the database record have different jobs. Return the token only after persistence succeeds, and limit how its cookie can be sent.

## Project files

- Reference implementation: `session.go`.
- Related files and checks: `database_test.go`, `family_test.go`, `go.mod`, `schema.sql`, `session_test.go`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference stores the digest, commits the family, and only then returns the raw token. `CurrentSession` also checks whether the family is active.

## What to check in the result

- Check `HttpOnly`, `Secure`, `SameSite`, and the `/api/v1/auth` path.
- A `SaveFamily` error must not return a token or leave a usable session.
- Use the supplied clock and check that an inactive family cannot authorize a session.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-46-exercise-01-session-storage --single-branch https://github.com/angularWorkshop/go.git answer-topic-46-exercise-01-session-storage
cd answer-topic-46-exercise-01-session-storage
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
