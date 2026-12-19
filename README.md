# Stopping a worker pool on failure or cancellation

**S12-T34-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/6d12b8c5-8629-4883-8bc1-218866167cf6/exercise/57778375-fadc-463c-8ac9-8e24c6a5ed30) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-34-exercise-02-pool-cancellation) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-34-exercise-02-pool-cancellation) · [Русский](README.ru.md)

## What you will do

Cancel dispatch and active tasks on failure, join every worker, and preserve the originating error.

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
git clone --branch answer-topic-34-exercise-02-pool-cancellation --single-branch https://github.com/angularWorkshop/go.git answer-topic-34-exercise-02-pool-cancellation
cd answer-topic-34-exercise-02-pool-cancellation
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

`-race` needs a supported Go/C toolchain with CGO enabled.

This runs only the checks shipped in this branch. It does not replace the full course checks.
