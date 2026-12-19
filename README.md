# Replacing a dependency and avoiding typed nil

**S06-T17-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/03b83c5b-8771-497e-aee3-0552f5a27716) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-17-exercise-02-composition-and-nil) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-17-exercise-02-composition-and-nil) · [Русский](README.ru.md)

## What you will do

Edit only service.go. Keep go.mod and trusted tests. From the root: gofmt -w service.go; go test -count=1 ./... . Requires Go 1.27.4; no external dependencies.

The server runner browser adapter is not published yet. Local author validation does not establish website readiness.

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
git clone --branch answer-topic-17-exercise-02-composition-and-nil --single-branch https://github.com/angularWorkshop/go.git answer-topic-17-exercise-02-composition-and-nil
cd answer-topic-17-exercise-02-composition-and-nil
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
