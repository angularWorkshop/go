# Returning a useful validation error

**S03-T09-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/d88bfab3-4f8d-4811-a9ea-a534b49bb97a) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-09-exercise-02-validation-errors) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-09-exercise-02-validation-errors) · [Русский](README.ru.md)

## What you will do

One accepted reference implementation.

Return an error for each invalid argument while preserving the exact success formula.

Edit only main.go. Public agreement: BookingCost(rate int64, hours int) (int64, error).

```text
Cost kopecks: 3897
Invalid: true
```

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

Compiling starter with incomplete logic.

Return an error for each invalid argument while preserving the exact success formula.

Edit only main.go. Public agreement: BookingCost(rate int64, hours int) (int64, error).

```text
Cost kopecks: 3897
Invalid: true
```

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-09-exercise-02-validation-errors --single-branch https://github.com/angularWorkshop/go.git answer-topic-09-exercise-02-validation-errors
cd answer-topic-09-exercise-02-validation-errors
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
