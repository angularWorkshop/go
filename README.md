# Choosing a room status with if and switch

**S02-T06-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/2f79f18d-f50d-402b-9406-4c7657a95855/exercise/5009414a-9754-48b3-b93b-05d0a2b405cc) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-06-exercise-01-conditions) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-06-exercise-01-conditions) · [Русский](README.ru.md)

## What you will do

S02-T06-E01 reference project. Read the walkthrough for the decisions behind this implementation.

Edit only main.go. go.mod and this README are provided. The managed browser workspace supplies the command adapter; you do not install Go or npm locally or edit infrastructure files. The trusted grader is provided separately, not part of the student task.

Keep capacity = 8 and occupied = 3 in separate initialized declarations at the start of main; preserve their names. Equivalent var declarations are accepted. Inputs range from -100 through 100. Capacity <= 0, occupied < 0, or occupied > capacity means invalid. Otherwise equality means full; all remaining valid inputs mean available. Choose with if/else, switch, or both, and print once. No specific implementation or comment is required. Checks mutate both declarations to exercise invalid, empty, exactly-full and last-free-seat cases.

Expected base stdout:

```text
Status: available
```

Finish with exit code 0, empty stderr, and no extra output. The final line ends with a newline. Source must match actual gofmt output.

Run these commands in the managed embedded terminal:

- `npm run run`: compile and show program output.
- `npm run format`: apply gofmt to the editable source.
- `npm test`: run the behavioral grader and formatting check.

The runtime also watches saved source changes automatically. Inspect the latest result after editing; an earlier passing result does not describe a changed file. The managed npm adapter is supplied when the project is packaged, not by adding files to this source snapshot.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

S02-T06-E01 starter project. The source compiles, but the full contract is not implemented.

Edit only main.go. go.mod and this README are provided. The managed browser workspace supplies the command adapter; you do not install Go or npm locally or edit infrastructure files. The trusted grader is provided separately, not part of the student task.

Keep capacity = 8 and occupied = 3 in separate initialized declarations at the start of main; preserve their names. Equivalent var declarations are accepted. Inputs range from -100 through 100. Capacity <= 0, occupied < 0, or occupied > capacity means invalid. Otherwise equality means full; all remaining valid inputs mean available. Choose with if/else, switch, or both, and print once. No specific implementation or comment is required. Checks mutate both declarations to exercise invalid, empty, exactly-full and last-free-seat cases.

Expected base stdout:

```text
Status: available
```

Finish with exit code 0, empty stderr, and no extra output. The final line ends with a newline. Source must match actual gofmt output.

Run these commands in the managed embedded terminal:

- `npm run run`: compile and show program output.
- `npm run format`: apply gofmt to the editable source.
- `npm test`: run the behavioral grader and formatting check.

The runtime also watches saved source changes automatically. Inspect the latest result after editing; an earlier passing result does not describe a changed file. The managed npm adapter is supplied when the project is packaged, not by adding files to this source snapshot.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-06-exercise-01-conditions --single-branch https://github.com/angularWorkshop/go.git answer-topic-06-exercise-01-conditions
cd answer-topic-06-exercise-01-conditions
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
