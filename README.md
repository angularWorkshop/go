# Replacing parallel lists with Room

**S05-T13-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/93561f60-7e90-4d4e-b146-c4d22ac366d3/exercise/d9e2b387-7533-4950-affb-0af5c69ff26a) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-13-exercise-01-room-struct) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-13-exercise-01-room-struct) · [Русский](README.ru.md)

## What you will do

The starter accepts every room in FilterRooms, skips the range checks in NewRoom and drops NameKey.

A room is a value with named fields, and validation decides whether that value means anything.

Изменяй только main.go. Публичное соглашение: Room; NewRoom(id int64, rawName string, capacity int, priceCents int64) (Room,error); FilterRooms(rooms []Room, minSeats int) []Room.
Edit only main.go. Public agreement: Room; NewRoom(id int64, rawName string, capacity int, priceCents int64) (Room,error); FilterRooms(rooms []Room, minSeats int) []Room.

```text
Cedar cedar 8 199 <nil>
1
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
git clone --branch answer-topic-13-exercise-01-room-struct --single-branch https://github.com/angularWorkshop/go.git answer-topic-13-exercise-01-room-struct
cd answer-topic-13-exercise-01-room-struct
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
