# Integers, fractions and division

**S02-T04-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/2f79f18d-f50d-402b-9406-4c7657a95855/exercise/eb09d2e4-fcab-4e8f-be3c-8a39538ed638) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-04-exercise-01-numeric-types) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-04-exercise-01-numeric-types) · [Русский](README.ru.md)

## What you will do

Reference solution for S02-T04-E01. Compute rent in whole kopecks, complete seat groups and leftover seats.

Required stdout, including the final newline:

```text
Cost kopecks: 3897
Full groups: 2
Remaining seats: 5
```

Exit 0; empty stderr; format main.go with gofmt. In the embedded terminal use npm run run to see output, npm run format to apply gofmt, and npm test to run the supplied checks. The runtime automatically rechecks saved source. The grader mutates declared inputs and observes public result types and values. A fixed copy of this output is not a solution. Keep initialized inputs on separate lines and the final brace on its own line.

The walkthrough explains the calculations; this is not the only accepted implementation.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

Compiling starter for S02-T04-E01. Compute rent in whole kopecks, complete seat groups and leftover seats.

Required stdout, including the final newline:

```text
Cost kopecks: 3897
Full groups: 2
Remaining seats: 5
```

Exit 0; empty stderr; format main.go with gofmt. In the embedded terminal use npm run run to see output, npm run format to apply gofmt, and npm test to run the supplied checks. The runtime automatically rechecks saved source. The grader mutates declared inputs and observes public result types and values. A fixed copy of this output is not a solution. Keep initialized inputs on separate lines and the final brace on its own line.

The starter intentionally computes incorrect values. It builds but must fail the target checks.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-04-exercise-01-numeric-types --single-branch https://github.com/angularWorkshop/go.git answer-topic-04-exercise-01-numeric-types
cd answer-topic-04-exercise-01-numeric-types
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
