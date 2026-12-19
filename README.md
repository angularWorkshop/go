# Rejecting unknown fields and trailing JSON

**S07-T19-E02 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/a22091ee-9b5f-47e9-94f5-e10edbdaa7e2/exercise/f203601c-7932-44f6-8ad9-af2d2fe28477) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-19-exercise-02-strict-json) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-19-exercise-02-strict-json) · [Русский](README.ru.md)

## What you will do

Edit only parse.go. Other source files, go.mod and tests are supplied. Commands: gofmt -w parse.go; go test -count=1 ./... . Go 1.27.4, no external dependencies.

The native project is not connected to the website browser environment yet. Local verification is not publication.

[Original task notes](TASK.md)

## Project files

- Edit only: `parse.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch lesson-topic-19-exercise-02-strict-json --single-branch https://github.com/angularWorkshop/go.git lesson-topic-19-exercise-02-strict-json
cd lesson-topic-19-exercise-02-strict-json
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
