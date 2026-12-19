# First run: main.go, compilation and checking the result

**S01-T01-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/766b9782-33ac-46ba-9acb-ef0bec9ae7be/exercise/537b9ad1-d428-4615-a2ed-bdfad1a4c3fd) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-01-exercise-01-first-run) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-01-exercise-01-first-run) · [Русский](README.ru.md)

## What you will do

The point is the output contract, not the number of `fmt.Println` calls. The checker compares the lines, their order, and the final newline.

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference prints the three required lines from `main`. A different number of print calls is fine if stdout is identical.

## What to check in the result

- Run the untouched starter first and compare its output with the sample.
- After editing, expect exactly `Hello, Go!`, `Rooms: 3`, and `Available: 2`, with a newline after the last line.
- `npm run run` shows the output; `npm test` checks the contract. A program can run successfully and still print the wrong report.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-01-exercise-01-first-run --single-branch https://github.com/angularWorkshop/go.git answer-topic-01-exercise-01-first-run
cd answer-topic-01-exercise-01-first-run
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.

[Original task notes](TASK.md)
