# Distinguishing a missing key from a zero value

**S04-T11-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/4ec9571e-60a9-4d9b-8a77-accb01298fcb) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-11-exercise-01-map-lookup) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-11-exercise-01-map-lookup) · [Русский](README.ru.md)

## What you will do

The starter decides that a key exists only when its value is non-zero and never removes anything.

A map stores values by key, and a second result reports whether the key exists.

Изменяй только main.go. Публичное соглашение: CountFloors(floors []int) map[int]int; FloorCount(counts map[int]int, floor int) (int, bool); RemoveFloor(counts map[int]int, floor int).
Edit only main.go. Public agreement: CountFloors(floors []int) map[int]int; FloorCount(counts map[int]int, floor int) (int, bool); RemoveFloor(counts map[int]int, floor int).

```text
2 true
0 false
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
git clone --branch answer-topic-11-exercise-01-map-lookup --single-branch https://github.com/angularWorkshop/go.git answer-topic-11-exercise-01-map-lookup
cd answer-topic-11-exercise-01-map-lookup
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
