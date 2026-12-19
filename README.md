# Parsing dates and comparing intervals

**S07-T21-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/a22091ee-9b5f-47e9-94f5-e10edbdaa7e2/exercise/936c8390-4cd1-4ce5-a1c5-09abdc96cbb0) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-21-exercise-01-time-intervals) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-21-exercise-01-time-intervals) · [Русский](README.ru.md)

## What you will do

Edit only interval.go; other files are provided. Commands: gofmt -w interval.go; go test -count=1 ./... . Go 1.27.4, no external dependencies.

This project is verified locally using native Go. The browser environment for this section is not published yet. Trusted tests are stored separately and supplied by the verifier; no tests in a starter project does not mean the exercise passed.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `interval.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `interval.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-21-exercise-01-time-intervals --single-branch https://github.com/angularWorkshop/go.git answer-topic-21-exercise-01-time-intervals
cd answer-topic-21-exercise-01-time-intervals
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
