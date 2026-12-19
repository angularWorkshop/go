# Preventing double booking in PostgreSQL

**S14-T43-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/b31d2125-7a4c-4e12-a724-da0b84abad13) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-43-exercise-02-prevent-overlaps) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-43-exercise-02-prevent-overlaps) · [Русский](README.ru.md)

## What you will do

Edit only constraints.sql. EDUTEC_TEST_DSN must address the supplied disposable database, never production.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `constraints.sql`.
- Related files and checks: `fixture_test.go`, `go.mod`, `integration_test.go`, `main.go`, `schema.sql`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `constraints.sql` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-43-exercise-02-prevent-overlaps --single-branch https://github.com/angularWorkshop/go.git answer-topic-43-exercise-02-prevent-overlaps
cd answer-topic-43-exercise-02-prevent-overlaps
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

```sh
go version
go build ./...
go test -race -tags integration -count=1 ./...
```

`-race` needs a supported Go/C toolchain with CGO enabled.

This runs only the checks shipped in this branch. It does not replace the full course checks.
