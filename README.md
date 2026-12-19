# Workshop: proving guarantees with two connections

**S14-T44-E02 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/40c8e86e-34f5-43c1-9be1-eceb36a0b7a8) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-44-exercise-02-db-concurrency-workshop) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-44-exercise-02-db-concurrency-workshop) · [Русский](README.ru.md)

## What you will do

Edit only regression_test.go. and use only the supplied disposable PostgreSQL EDUTEC_TEST_DSN.

[Original task notes](TASK.md)

## Project files

- Edit only: `regression_test.go`.
- Related files and checks: `fixture_test.go`, `go.mod`, `quality_test.go`, `schema.sql`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch lesson-topic-44-exercise-02-db-concurrency-workshop --single-branch https://github.com/angularWorkshop/go.git lesson-topic-44-exercise-02-db-concurrency-workshop
cd lesson-topic-44-exercise-02-db-concurrency-workshop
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
