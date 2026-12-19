# Explicit conversions and numeric limits

**S02-T04-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/2f79f18d-f50d-402b-9406-4c7657a95855/exercise/b1875392-302c-46b6-8c7d-712f6267fc1b) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-04-exercise-02-conversions-and-limits) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-04-exercise-02-conversions-and-limits) · [Русский](README.ru.md)

## What you will do

Reference solution for S02-T04-E02. Repair lost kopecks and expose what an explicit fractional conversion discards.

Required stdout, including the final newline:

```text
Cost kopecks: 3897
Whole sample hours: 3
Discarded hours: 0.75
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

Compiling starter for S02-T04-E02. Repair lost kopecks and expose what an explicit fractional conversion discards.

Required stdout, including the final newline:

```text
Cost kopecks: 3897
Whole sample hours: 3
Discarded hours: 0.75
```

Exit 0; empty stderr; format main.go with gofmt. In the embedded terminal use npm run run to see output, npm run format to apply gofmt, and npm test to run the supplied checks. The runtime automatically rechecks saved source. The grader mutates declared inputs and observes public result types and values. A fixed copy of this output is not a solution. Keep initialized inputs on separate lines and the final brace on its own line.

The starter intentionally computes incorrect values. It builds but must fail the target checks.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-04-exercise-02-conversions-and-limits --single-branch https://github.com/angularWorkshop/go.git answer-topic-04-exercise-02-conversions-and-limits
cd answer-topic-04-exercise-02-conversions-and-limits
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
