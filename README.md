# What vet, coverage and fuzzing tell you

**S08-T24-E01 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/fb1c36fe-567b-41dd-8d47-96c0ba113fd5/exercise/6651bdf4-85e8-4d2b-ba09-b88ae66e01b2) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-24-exercise-01-vet-fuzz-basics) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-24-exercise-01-vet-fuzz-basics) · [Русский](README.ru.md)

## What you will do

Edit only format.go normalize_test.go. Other source and module files are supplied.

gofmt -w format.go normalize_test.go; go test -count=1 ./...; go vet ./... .

A separate trusted supervisor runs unchanged tests against the reference and mutants. It is absent from the starter; an empty local green test is not acceptance. Native website execution is not published yet.

[Original task notes](TASK.md)

## Project files

- Edit only: `format.go`, `normalize_test.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch lesson-topic-24-exercise-01-vet-fuzz-basics --single-branch https://github.com/angularWorkshop/go.git lesson-topic-24-exercise-01-vet-fuzz-basics
cd lesson-topic-24-exercise-01-vet-fuzz-basics
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Some starter checks may fail until you implement the task. Start with the first clear mismatch against the task.

This runs only the checks shipped in this branch. It does not replace the full course checks.
