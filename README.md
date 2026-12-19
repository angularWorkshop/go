# Understanding go.mod and import paths

**S06-T16-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/9c9d1920-7eca-4e4b-b373-537c416d0ce4) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-16-exercise-01-go-mod) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-16-exercise-01-go-mod) · [Русский](README.ru.md)

## What you will do

Edit catalog/catalog.go and report/report.go. Keep go.mod and public signatures. The complete task is in theory.en.md.

From the module root: go test -count=1 ./...; gofmt -w catalog/catalog.go report/report.go. Go 1.27.4; no external dependencies.

This project targets the server runner. Its browser adapter is not published yet; local author validation is not proof of website readiness.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `catalog/catalog.go`, `report/report.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `catalog/catalog.go`, `report/report.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-16-exercise-01-go-mod --single-branch https://github.com/angularWorkshop/go.git answer-topic-16-exercise-01-go-mod
cd answer-topic-16-exercise-01-go-mod
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
