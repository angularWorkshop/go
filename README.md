# Bounding a resource and initializing once

**S12-T35-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/6d12b8c5-8629-4883-8bc1-218866167cf6/exercise/ea51df50-e250-4e6c-aacc-7dd5903631e3) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-35-exercise-02-once-and-semaphore) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-35-exercise-02-once-and-semaphore) · [Русский](README.ru.md)

## What you will do

Bound concurrent upstream calls and perform one finite initialization, preserving its cached error.

Edit only lesson.go. Other source, tests, and the module are supplied.

Native Go with CGO and a C compiler is required. Local verification does not establish a published browser runner. An ordinary successful run is not a race-detector substitute.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `lesson.go`.
- Related files and checks: `go.mod`, `lesson_test.go`, `main.go`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `lesson.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-35-exercise-02-once-and-semaphore --single-branch https://github.com/angularWorkshop/go.git answer-topic-35-exercise-02-once-and-semaphore
cd answer-topic-35-exercise-02-once-and-semaphore
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

`-race` needs a supported Go/C toolchain with CGO enabled.

This runs only the checks shipped in this branch. It does not replace the full course checks.
