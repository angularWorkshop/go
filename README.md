# What gets copied when passing a struct

**S05-T13-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/274431b0-d184-4969-acdf-6e730697fab0) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-13-exercise-02-value-copy) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-13-exercise-02-value-copy) · [Русский](README.ru.md)

## What you will do

The starter returns the same Room, so both sides share one Equipment array and change together.

Copying scalars does not copy the slice array: independence has to be created on purpose.

Изменяй только main.go. Публичное соглашение: CloneRoom(room Room) Room.
Edit only main.go. Public agreement: CloneRoom(room Room) Room.

```text
Cedar [screen] Pine [board]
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
git clone --branch answer-topic-13-exercise-02-value-copy --single-branch https://github.com/angularWorkshop/go.git answer-topic-13-exercise-02-value-copy
cd answer-topic-13-exercise-02-value-copy
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
