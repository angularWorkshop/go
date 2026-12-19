# Configuring startup, readiness and shutdown

**S18-T59-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/d0b7e5ee-301c-42f8-9ad7-73c59b429bc5) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-59-exercise-01-final-operations) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-59-exercise-01-final-operations) · [Русский](README.ru.md)

## What you will do

Theory, three hints, solution walkthrough, acceptance criteria and trusted tests live one directory above. README.ru.md is the Russian version. Never use a production DSN, real keys or credentials. This is prepared course code, not a public runner or published application.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `ops.go`.
- Related files and checks: `cmd/server/main.go`, `Dockerfile`, `go.mod`, `schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `ops.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- No secrets appear in logs
- A database failure changes readiness
- No active work remains after shutdown completes

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-59-exercise-01-final-operations --single-branch https://github.com/angularWorkshop/go.git answer-topic-59-exercise-01-final-operations
cd answer-topic-59-exercise-01-final-operations
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
