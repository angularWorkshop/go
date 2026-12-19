# Describing behavior with an interface

**S06-T17-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/d3955241-2e77-43d2-a9e5-a8d7b642577f) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-17-exercise-01-implicit-interface) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-17-exercise-01-implicit-interface) · [Русский](README.ru.md)

## What you will do

Edit only catalog.go. Keep go.mod and trusted tests. From the root: gofmt -w catalog.go; go test -count=1 ./... . Requires Go 1.27.4; no external dependencies.

The server runner browser adapter is not published yet. Local author validation does not establish website readiness.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `catalog.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `catalog.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-17-exercise-01-implicit-interface --single-branch https://github.com/angularWorkshop/go.git answer-topic-17-exercise-01-implicit-interface
cd answer-topic-17-exercise-01-implicit-interface
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
