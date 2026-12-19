# Practice: a consistent collection report

**S04-T12-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/266c6faf-5a30-4880-89fe-7848a2b4ecaf/exercise/69db87b1-d6b3-495c-ae2d-49a3615ca8fb) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-12-exercise-02-collection-report) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-12-exercise-02-collection-report) · [Русский](README.ru.md)

## What you will do

The starter returns the number of names instead of the selected count, a zero total, and the input slice as labels.

The report counts rows, seats, and labels from one selection of the data.

Изменяй только main.go. Публичное соглашение: CollectionReport(names []string, seats []int, minSeats int) (int, int, []string, error).
Edit only main.go. Public agreement: CollectionReport(names []string, seats []int, minSeats int) (int, int, []string, error).

```text
2 18 [Z] <nil>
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
git clone --branch answer-topic-12-exercise-02-collection-report --single-branch https://github.com/angularWorkshop/go.git answer-topic-12-exercise-02-collection-report
cd answer-topic-12-exercise-02-collection-report
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
