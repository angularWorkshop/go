# Covering boundaries with table-driven tests

**S08-T22-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/fb1c36fe-567b-41dd-8d47-96c0ba113fd5/exercise/44f1112e-cd75-4205-aa95-e6df228f7b38) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-22-exercise-02-table-tests) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-22-exercise-02-table-tests) · [Русский](README.ru.md)

## What you will do

Edit only interval_test.go. Application code is provided. Start with theory.en.md. gofmt -w interval_test.go; go test -count=1 ./... .

Empty tests may produce a green local command, not acceptance. Separate trusted assessment runs unchanged tests against correct and faulty implementations. It is not included in the starter. Native browser execution for this section is not published yet.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `interval_test.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `interval_test.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-22-exercise-02-table-tests --single-branch https://github.com/angularWorkshop/go.git answer-topic-22-exercise-02-table-tests
cd answer-topic-22-exercise-02-table-tests
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.
