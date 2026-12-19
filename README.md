# Replacing a clock and a repository in tests

**S08-T23-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/fb1c36fe-567b-41dd-8d47-96c0ba113fd5/exercise/ec8051fc-0241-4cbd-b99c-6f7c88f6e883) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-23-exercise-01-fakes-and-clocks) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-23-exercise-01-fakes-and-clocks) · [Русский](README.ru.md)

## What you will do

Edit only permit_test.go. Application code and module are immutable.

gofmt -w permit_test.go; go test -count=1 ./... .

Trusted assessment is stored separately and runs unchanged tests against correct code and mutants. Empty tests do not mean acceptance. Native browser execution is not published yet.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `permit_test.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `permit_test.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-23-exercise-01-fakes-and-clocks --single-branch https://github.com/angularWorkshop/go.git answer-topic-23-exercise-01-fakes-and-clocks
cd answer-topic-23-exercise-01-fakes-and-clocks
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.
