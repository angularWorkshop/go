# Reproducing a concurrency bug without sleeps

**S12-T36-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/6d12b8c5-8629-4883-8bc1-218866167cf6/exercise/d07aefea-6c9d-4c2f-96eb-c04c7333d499) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-36-exercise-02-concurrency-regressions) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-36-exercise-02-concurrency-regressions) · [Русский](README.ru.md)

## What you will do

Write barrier-based regression tests for atomic reservation, queue cancellation and independent snapshots; run unchanged tests against deliberate implementation defects.

Edit only regression_test.go. Other source, trusted checks, and the module are supplied.

Native Go with CGO and a C compiler is required. Local verification does not establish a published browser runner. An ordinary successful run is not a race-detector substitute.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `regression_test.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `regression_test.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-36-exercise-02-concurrency-regressions --single-branch https://github.com/angularWorkshop/go.git answer-topic-36-exercise-02-concurrency-regressions
cd answer-topic-36-exercise-02-concurrency-regressions
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

`-race` needs a supported Go/C toolchain with CGO enabled.

This runs only the checks shipped in this branch. It does not replace the full course checks.
