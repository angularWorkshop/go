# Handling an upstream HTTP response

**S10-T30-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/ed0cdf41-d695-4c8d-af36-013d00ef676e/exercise/fd512387-f0b3-48d1-924e-0f9f2ab58e6f) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-30-exercise-01-client-response) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-30-exercise-01-client-response) · [Русский](README.ru.md)

## What you will do

Consume an upstream response while distinguishing transport success from HTTP success.

Edit only lesson.go. Other source files and go.mod are supplied.

Native educational practice without a published browser runner. Do not expose this unauthenticated API to the internet.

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
git clone --branch answer-topic-30-exercise-01-client-response --single-branch https://github.com/angularWorkshop/go.git answer-topic-30-exercise-01-client-response
cd answer-topic-30-exercise-01-client-response
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.
