# Exports, internal and application wiring

**S06-T16-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/eab34fb7-05eb-4d36-ba3a-74eb5fcc0485/exercise/60003859-30d6-4e12-ac71-2406a031e823) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-16-exercise-02-package-boundaries) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-16-exercise-02-package-boundaries) · [Русский](README.ru.md)

## What you will do

The starter intentionally contains an import cycle and does not build. Edit internal/catalog/catalog.go and internal/report/report.go; go.mod, cmd/report/main.go and tests are supplied and immutable. for the full task.

After the fix: go build ./...; go test -count=1 ./...; go run ./cmd/report. Expected output: Rooms: 2 followed by Seats: 10, each ending with a newline. Go 1.27.4, no external dependencies.

This project targets the server runner. The browser integration is not published yet; local author validation does not establish application readiness.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `internal/catalog/catalog.go`, `internal/report/report.go`.
- Related files and checks: `cmd/report/main.go`, `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `internal/catalog/catalog.go`, `internal/report/report.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-16-exercise-02-package-boundaries --single-branch https://github.com/angularWorkshop/go.git answer-topic-16-exercise-02-package-boundaries
cd answer-topic-16-exercise-02-package-boundaries
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
