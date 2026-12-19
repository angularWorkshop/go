# Proving booking and migration consistency

**S18-T58-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/fd34e3ee-ae5a-4690-b461-355e3f5ba9e6) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-58-exercise-01-final-booking-consistency) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-58-exercise-01-final-booking-consistency) · [Русский](README.ru.md)

## What you will do

Theory, three hints, solution walkthrough, acceptance criteria and trusted tests live one directory above. README.ru.md is the Russian version. Never use a production DSN, real keys or credentials. This is prepared course code, not a public runner or published application.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `booking.go`, `schema.sql`.
- Related files and checks: `cmd/server/main.go`, `Dockerfile`, `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `booking.go`, `schema.sql` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- At most one conflicting booking succeeds
- Tables contain no partial records
- Repeating the migration run is safe

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-58-exercise-01-final-booking-consistency --single-branch https://github.com/angularWorkshop/go.git answer-topic-58-exercise-01-final-booking-consistency
cd answer-topic-58-exercise-01-final-booking-consistency
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
