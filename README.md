# Missing values versus zero values

**S05-T14-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/3a03bd0b-c076-43f0-a18a-1edf0b468937) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-14-exercise-02-optional-values) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-14-exercise-02-optional-values) · [Русский](README.ru.md)

## What you will do

The starter treats zero as absent, skips price validation and returns the same room.

A pointer field tells absent from zero, and validating before applying makes a patch atomic.

Изменяй только main.go. Публичное соглашение: RoomPatch { Capacity *int; PriceCents *int64 }; ApplyPatch(room Room, patch RoomPatch) (Room,error).
Edit only main.go. Public agreement: RoomPatch { Capacity *int; PriceCents *int64 }; ApplyPatch(room Room, patch RoomPatch) (Room,error).

```text
199 0 8 <nil>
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
git clone --branch answer-topic-14-exercise-02-optional-values --single-branch https://github.com/angularWorkshop/go.git answer-topic-14-exercise-02-optional-values
cd answer-topic-14-exercise-02-optional-values
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
