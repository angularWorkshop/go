# Exchanging a refresh token exactly once

**S15-T48-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/9879fb84-70b5-44ff-bf46-bd4f3f10bf6f) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-48-exercise-01-atomic-refresh) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-48-exercise-01-atomic-refresh) · [Русский](README.ru.md)

## What you will do

This exercise is about storage atomicity rather than token format. Marking the old record and inserting its replacement must be observed as one operation.

## Project files

- Reference implementation: `rotate.go`.
- Related files and checks: `database_test.go`, `deadline_test.go`, `go.mod`, `postgres_atomicity_test.go`, `rotate_test.go`, `schema.sql`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference reads and checks the record, marks it rotated, and creates its replacement inside `store.Run`, so SQL errors cannot leave a partial update.

## What to check in the result

- A successful rotation leaves exactly one active replacement.
- If creating the replacement fails, the old record must not remain marked as used.
- Reusing a known used record returns the specified rejection and revokes its family.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-48-exercise-01-atomic-refresh --single-branch https://github.com/angularWorkshop/go.git answer-topic-48-exercise-01-atomic-refresh
cd answer-topic-48-exercise-01-atomic-refresh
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
