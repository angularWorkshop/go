# Encoding and decoding Room as JSON

**S07-T19-E01 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/a22091ee-9b5f-47e9-94f5-e10edbdaa7e2/exercise/cde2f8db-6fdd-4037-a143-f2a71fb3dfa9) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-19-exercise-01-json-encoding) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-19-exercise-01-json-encoding) · [Русский](README.ru.md)

## What you will do

Edit only room.go. Other source files, go.mod and tests are supplied. Commands: gofmt -w room.go; go test -count=1 ./... . Go 1.27.4, no external dependencies.

The native project is not connected to the website browser environment yet. Local verification is not publication.

[Original task notes](TASK.md)

## Project files

- Edit only: `room.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch lesson-topic-19-exercise-01-json-encoding --single-branch https://github.com/angularWorkshop/go.git lesson-topic-19-exercise-01-json-encoding
cd lesson-topic-19-exercise-01-json-encoding
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
