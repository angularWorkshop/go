# Choosing a value or pointer receiver

**S05-T15-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/bb0c9da9-1b78-45a7-b938-9826fa50da2e) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-15-exercise-01-method-receivers) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-15-exercise-01-method-receivers) · [Русский](README.ru.md)

## What you will do

The starter declares the setter with a value receiver, so the update is lost in the copy.

The receiver decides whether a method reads the room or changes it.

Изменяй только main.go. Публичное соглашение: (Room).Label() string; (*Room).SetCapacity(capacity int) error.
Edit only main.go. Public agreement: (Room).Label() string; (*Room).SetCapacity(capacity int) error.

```text
Cedar: 8 seats
Cedar: 12 seats <nil>
```

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-15-exercise-01-method-receivers --single-branch https://github.com/angularWorkshop/go.git answer-topic-15-exercise-01-method-receivers
cd answer-topic-15-exercise-01-method-receivers
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
