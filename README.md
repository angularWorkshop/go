# Extracting a price calculation into a function

**S03-T07-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/c6c6caec-8ce6-4957-aac7-b51412916d88) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-07-exercise-01-parameters-and-return) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-07-exercise-01-parameters-and-return) · [Русский](README.ru.md)

## What you will do

One accepted reference implementation.

Parameters receive values and the returned price stays separate from printing.

Edit only main.go. Public agreement: TotalPrice(rateCents int64, hours int) int64.

```text
Cost kopecks: 3897
```

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

Compiling starter with incomplete logic.

Parameters receive values and the returned price stays separate from printing.

Edit only main.go. Public agreement: TotalPrice(rateCents int64, hours int) int64.

```text
Cost kopecks: 3897
```

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-07-exercise-01-parameters-and-return --single-branch https://github.com/angularWorkshop/go.git answer-topic-07-exercise-01-parameters-and-return
cd answer-topic-07-exercise-01-parameters-and-return
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
