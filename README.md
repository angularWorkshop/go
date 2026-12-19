# Finding a data race and protecting a counter

**S11-T31-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/fbd8c55e-25bc-46bd-8619-b2afbb65ffd0/exercise/3e8dd25b-1b62-4262-aa4a-106009e1777a) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-31-exercise-02-race-and-mutex) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-31-exercise-02-race-and-mutex) · [Русский](README.ru.md)

## What you will do

Protect a shared counter invariant with a noncopied mutex and validate with the real race detector.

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
git clone --branch answer-topic-31-exercise-02-race-and-mutex --single-branch https://github.com/angularWorkshop/go.git answer-topic-31-exercise-02-race-and-mutex
cd answer-topic-31-exercise-02-race-and-mutex
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

`-race` needs a supported Go/C toolchain with CGO enabled.

This runs only the checks shipped in this branch. It does not replace the full course checks.
