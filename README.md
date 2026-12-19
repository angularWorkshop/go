# Building a formatted report

**S01-T02-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/766b9782-33ac-46ba-9acb-ef0bec9ae7be/exercise/a5ca36f2-a7e1-4e33-9b43-018f1260cb85) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-02-exercise-02-formatted-output) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-02-exercise-02-formatted-output) · [Русский](README.ru.md)

## What you will do

This is the reference solution for S01-T02-E02.

Edit main.go in the course browser workspace. Run shows the program output. Check validates the lesson contract. Format invokes gofmt. No local installation is needed.

Expected stdout:

```text
Room Cedar: 8 seats
Total rooms: 8
Free rooms: 5
```

The starter compiles but only passes 10 of 11 checks. The reference passes all 11.

Only main.go is editable. go.mod and the trusted checks belong to the environment.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

This is the starter for S01-T02-E02.

Edit main.go in the course browser workspace. Run shows the program output. Check validates the lesson contract. Format invokes gofmt. No local installation is needed.

Expected stdout:

```text
Room Cedar: 8 seats
Total rooms: 8
Free rooms: 5
```

The starter compiles but only passes 10 of 11 checks. The reference passes all 11.

Only main.go is editable. go.mod and the trusted checks belong to the environment.

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-02-exercise-02-formatted-output --single-branch https://github.com/angularWorkshop/go.git answer-topic-02-exercise-02-formatted-output
cd answer-topic-02-exercise-02-formatted-output
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
