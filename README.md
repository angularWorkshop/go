# Testing files, errors and state isolation

**S08-T23-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/fb1c36fe-567b-41dd-8d47-96c0ba113fd5/exercise/6ffe5332-52b8-41d0-983e-8fd2a4649d65) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-23-exercise-02-files-and-errors-tests) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-23-exercise-02-files-and-errors-tests) · [Русский](README.ru.md)

## What you will do

Edit only import_test.go. Application code and module are immutable.

gofmt -w import_test.go; go test -count=1 ./... .

Trusted assessment is stored separately and runs unchanged tests against correct code and mutants. Empty tests do not mean acceptance. Native browser execution is not published yet.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `import_test.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `import_test.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-23-exercise-02-files-and-errors-tests --single-branch https://github.com/angularWorkshop/go.git answer-topic-23-exercise-02-files-and-errors-tests
cd answer-topic-23-exercise-02-files-and-errors-tests
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.
