# Writing an HTTP handler

**S09-T25-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/928e79ad-610b-493d-8521-8042cf5cc3d5/exercise/d539e443-6df5-4292-a3fc-6482442bdc6f) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-25-exercise-01-http-handler) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-25-exercise-01-http-handler) · [Русский](README.ru.md)

## What you will do

You can test an HTTP handler without running a server: call it with a request and inspect the status, headers, and body.

## Project files

- Reference implementation: `lesson.go`.
- Related files and checks: `go.mod`, `lesson_test.go`, `main.go`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference writes the health response through `http.ResponseWriter`. The test calls the handler directly.

## What to check in the result

- Work in `lesson.go`; the helpers and tests are provided.
- Check the status, content type, and body separately: a correct body does not make an incorrect status acceptable.
- Do not start a listening server just to test the handler.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-25-exercise-01-http-handler --single-branch https://github.com/angularWorkshop/go.git answer-topic-25-exercise-01-http-handler
cd answer-topic-25-exercise-01-http-handler
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.

[Original task notes](TASK.md)
