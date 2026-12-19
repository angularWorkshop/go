# Tracing values line by line

**S01-T03-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/766b9782-33ac-46ba-9acb-ef0bec9ae7be/exercise/299ffba5-ede4-4fc8-822d-003c332b3c8c) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-03-exercise-01-trace-values) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-03-exercise-01-trace-values) · [Русский](README.ru.md)

## What you will do

This is the reference solution for S01-T03-E01.

Edit main.go in the course browser workspace. The runtime automatically watches saved source. Use these commands in the embedded terminal:

```text
npm run run
npm test
npm run format
```

They run the program, check the contract and format the source respectively. Run npm test again after formatting. The environment provides these commands; no local installation is needed.

Expected stdout:

```text
Rooms: 12
Taken: 7
Free: 5
```

The starter compiles but only passes 6 of 11 checks. The reference passes all 11.

Only main.go is editable. go.mod and the trusted checks belong to the environment.

Automated checks confirm behaviour and nonempty comment presence only. AC03 is a separate manual reflection: the explanation must identify the premature free-room computation. Green checks do not certify its meaning.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

This is the starter for S01-T03-E01.

Edit main.go in the course browser workspace. The runtime automatically watches saved source. Use these commands in the embedded terminal:

```text
npm run run
npm test
npm run format
```

They run the program, check the contract and format the source respectively. Run npm test again after formatting. The environment provides these commands; no local installation is needed.

Expected stdout:

```text
Rooms: 12
Taken: 7
Free: 5
```

The starter compiles but only passes 6 of 11 checks. The reference passes all 11.

Only main.go is editable. go.mod and the trusted checks belong to the environment.

Automated checks confirm behaviour and nonempty comment presence only. AC03 is a separate manual reflection: the explanation must identify the premature free-room computation. Green checks do not certify its meaning.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-03-exercise-01-trace-values --single-branch https://github.com/angularWorkshop/go.git answer-topic-03-exercise-01-trace-values
cd answer-topic-03-exercise-01-trace-values
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
