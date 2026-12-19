# When two slices share data

**S04-T10-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/2105dc91-6122-4938-9fea-882689799bad) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-10-exercise-02-slice-aliasing) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-10-exercise-02-slice-aliasing) · [Русский](README.ru.md)

## What you will do

The starter returns the same slice instead of a clone, so changing the result also changes the source data.

A clone and a prefix live in their own storage, and nil stays nil.

Изменяй только main.go. Публичное соглашение: CloneSeats(values []int) []int; FirstSeats(values []int, n int) ([]int, error).
Edit only main.go. Public agreement: CloneSeats(values []int) []int; FirstSeats(values []int, n int) ([]int, error).

```text
[4 7 2] [99 7]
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
git clone --branch answer-topic-10-exercise-02-slice-aliasing --single-branch https://github.com/angularWorkshop/go.git answer-topic-10-exercise-02-slice-aliasing
cd answer-topic-10-exercise-02-slice-aliasing
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
