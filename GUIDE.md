# Handing off the project and explaining its decisions

**S18-T60-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/bce3b296-35db-40af-b302-5e6d55a6f570) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-60-exercise-02-final-handoff) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-60-exercise-02-final-handoff) · [Русский](GUIDE.ru.md)

## What you will do

This guide explains how to approach the assignment. The branch's `README.md` and `README.ru.md` remain student deliverables.

HTTP → strict JSON → verified session → service → PostgreSQL constraint → commit → response. Technical health routes do not require a session. Private ownership comes from the verified session; admin authority is checked explicitly.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `README.md`, `README.ru.md`, `handoff.json`.
- Related files and checks: `cmd/server/main.go`, `Dockerfile`, `go.mod`, `schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `README.md`, `README.ru.md`, `handoff.json` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- Another reviewer reproduces the run on a temporary stand
- RU and EN describe the same behavior
- The summary promises no guarantees that were not checked

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-60-exercise-02-final-handoff --single-branch https://github.com/angularWorkshop/go.git answer-topic-60-exercise-02-final-handoff
cd answer-topic-60-exercise-02-final-handoff
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
