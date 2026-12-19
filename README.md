# Passing an address to update a room

**S05-T14-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/66b9b9e9-0ef5-4e9b-b8e4-2eb47d73570c) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-14-exercise-01-pointer-basics) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-14-exercise-01-pointer-basics) · [Русский](README.ru.md)

## What you will do

The starter writes the name before validating it and never checks a nil receiver.

A pointer receiver method changes the caller room, but only after the name has passed the check.

Изменяй только main.go. Публичное соглашение: RenameRoom(room *Room, name string) error.
Edit only main.go. Public agreement: RenameRoom(room *Room, name string) error.

```text
СОСНА сосна <nil>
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
git clone --branch answer-topic-14-exercise-01-pointer-basics --single-branch https://github.com/angularWorkshop/go.git answer-topic-14-exercise-01-pointer-basics
cd answer-topic-14-exercise-01-pointer-basics
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
