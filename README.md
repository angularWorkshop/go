# Parsing a number and handling errors

**S03-T09-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/7989ce46-556e-4926-9387-e15a3b1b59c5) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-09-exercise-01-parse-input) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-09-exercise-01-parse-input) · [Русский](README.ru.md)

## What you will do

One accepted reference implementation.

Return parsing errors without mixing them with capacity policy.

Edit only main.go. Public agreement: ParseCapacity(raw string) (int, error).

```text
Capacity: 24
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

Return parsing errors without mixing them with capacity policy.

Edit only main.go. Public agreement: ParseCapacity(raw string) (int, error).

```text
Capacity: 24
Invalid: true
```

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-09-exercise-01-parse-input --single-branch https://github.com/angularWorkshop/go.git answer-topic-09-exercise-01-parse-input
cd answer-topic-09-exercise-01-parse-input
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
