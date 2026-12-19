# Adding context while preserving an error

**S06-T18-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/2067a56d-23c5-4d46-8232-fb5f9055f1b4) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-18-exercise-01-wrap-and-inspect) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-18-exercise-01-wrap-and-inspect) · [Русский](README.ru.md)

## What you will do

Edit only service.go. Keep go.mod and trusted tests. Commands: gofmt -w service.go; go test -count=1 ./... . Uses Go 1.27.4 without external dependencies.

This native project is not connected to the website browser runner yet. Local author execution is not publication evidence.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `service.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `service.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-18-exercise-01-wrap-and-inspect --single-branch https://github.com/angularWorkshop/go.git answer-topic-18-exercise-01-wrap-and-inspect
cd answer-topic-18-exercise-01-wrap-and-inspect
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
