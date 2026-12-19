# Replacing memory with PostgreSQL without changing the API

**S14-T42-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/fe0d379b-f194-4bbe-bea5-9fd9947d7f6d) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-42-exercise-02-postgres-repository) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-42-exercise-02-postgres-repository) · [Русский](README.ru.md)

## What you will do

Edit only lesson.go. EDUTEC_TEST_DSN must address the supplied disposable database, never production.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `lesson.go`.
- Related files and checks: `fixture_test.go`, `go.mod`, `integration_test.go`, `main.go`, `process_test.go`, `schema.sql`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `lesson.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-42-exercise-02-postgres-repository --single-branch https://github.com/angularWorkshop/go.git answer-topic-42-exercise-02-postgres-repository
cd answer-topic-42-exercise-02-postgres-repository
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

```sh
go version
go build ./...
go test -race -tags integration -count=1 ./...
```

`-race` needs a supported Go/C toolchain with CGO enabled.

This runs only the checks shipped in this branch. It does not replace the full course checks.
