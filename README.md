# Combining multiple queries in a transaction

**S14-T43-E01 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/fca4fd6f-9d05-41a6-a7f1-5c09467d8b69) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-43-exercise-01-transactions) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-43-exercise-01-transactions) · [Русский](README.ru.md)

## What you will do

Edit only lesson.go. EDUTEC_TEST_DSN must address the supplied disposable database, never production.

[Original task notes](TASK.md)

## Project files

- Edit only: `lesson.go`.
- Related files and checks: `fixture_test.go`, `go.mod`, `integration_test.go`, `main.go`, `schema.sql`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch lesson-topic-43-exercise-01-transactions --single-branch https://github.com/angularWorkshop/go.git lesson-topic-43-exercise-01-transactions
cd lesson-topic-43-exercise-01-transactions
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

```sh
go version
go build ./...
go test -race -tags integration -count=1 ./...
```

`-race` needs a supported Go/C toolchain with CGO enabled.

Some starter checks may fail until you implement the task. Start with the first clear mismatch against the task.

This runs only the checks shipped in this branch. It does not replace the full course checks.
