# Formatting and your first compile error

**S01-T01-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/766b9782-33ac-46ba-9acb-ef0bec9ae7be/exercise/4b0f7804-e274-4640-8ffe-1ad8f37a26a6) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-01-exercise-02-format-and-build) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-01-exercise-02-format-and-build) · [Русский](README.ru.md)

## What you will do

Separate a syntax error from incorrect program output. Until the source parses, nothing runs.

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference fixes the `main` declaration while keeping the report data intact. Check formatting after repairing the syntax.

## What to check in the result

- Run the starter and find the first compiler diagnostic in `main.go`.
- Repair the syntax without changing the three report lines.
- Then run `npm run format`, `npm run run`, and `npm test`.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-01-exercise-02-format-and-build --single-branch https://github.com/angularWorkshop/go.git answer-topic-01-exercise-02-format-and-build
cd answer-topic-01-exercise-02-format-and-build
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.

[Original task notes](TASK.md)
