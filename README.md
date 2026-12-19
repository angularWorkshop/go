# Returning a value and a found flag

**S03-T07-E02 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/2f7e0508-3120-4489-b55f-a5b61280c63f) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-07-exercise-02-multiple-results) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-07-exercise-02-multiple-results) · [Русский](README.ru.md)

## What you will do

Compiling starter with incomplete logic.

A zero price differs from absence through the returned flag.

Edit only main.go. Public agreement: PriceFor(code string) (int64, bool).

```text
CEDAR: 1299 true
ELM: 0 true
UNKNOWN: 0 false
```

[Original task notes](TASK.md)

## Project files

- Edit only: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch lesson-topic-07-exercise-02-multiple-results --single-branch https://github.com/angularWorkshop/go.git lesson-topic-07-exercise-02-multiple-results
cd lesson-topic-07-exercise-02-multiple-results
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
