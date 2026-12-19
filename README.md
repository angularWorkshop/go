# Filtering and sorting without changing the input

**S04-T12-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/ef75e90c-6692-4fa5-acdb-f0f45f315ab6) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-12-exercise-01-filter-and-sort) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-12-exercise-01-filter-and-sort) · [Русский](README.ru.md)

## What you will do

The starter returns the input slice with no filtering or sorting, so the result shares storage with the input.

The filter builds a new slice and slices.Sort orders numbers by value.

Изменяй только main.go. Публичное соглашение: FilterSeats(values []int, minSeats int) []int.
Edit only main.go. Public agreement: FilterSeats(values []int, minSeats int) []int.

```text
[8 8 12]
[12 4 8 8]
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
git clone --branch answer-topic-12-exercise-01-filter-and-sort --single-branch https://github.com/angularWorkshop/go.git answer-topic-12-exercise-01-filter-and-sort
cd answer-topic-12-exercise-01-filter-and-sort
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
