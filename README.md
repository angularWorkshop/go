# Using io.Reader and closing resources

**S07-T20-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/a22091ee-9b5f-47e9-94f5-e10edbdaa7e2/exercise/e03bae4b-9121-476e-9ee4-4344aabc4c7a) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-20-exercise-01-reader-writer-defer) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-20-exercise-01-reader-writer-defer) · [Русский](README.ru.md)

## What you will do

Edit only io.go. Other files and trusted checks are supplied. Commands: gofmt -w io.go; go test -count=1 ./... . Go 1.27.4, no network. Filesystem checks use only their own temporary directories.

This project is not connected to the website native browser runner yet. Local execution is not proof of website integration.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `io.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `io.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-20-exercise-01-reader-writer-defer --single-branch https://github.com/angularWorkshop/go.git answer-topic-20-exercise-01-reader-writer-defer
cd answer-topic-20-exercise-01-reader-writer-defer
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
