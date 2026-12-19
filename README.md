# Workshop: reviewing AI-generated Go code

**S17-T56-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/3cddebe5-f406-4e9d-9381-6db6f7d67c23) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-56-exercise-02-review-workshop) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-56-exercise-02-review-workshop) · [Русский](README.ru.md)

## What you will do

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

Repair resource cleanup, context propagation, the half-open date interval, and atomic claims. Reproduce all four defects and run actual -race. State the remaining PostgreSQL integration limits.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`, `lesson_test.go`.
- Go version: `1.23.0`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- All four defects are reproduced by observations
- Each regression fails before the fix
- Behavior checking was not replaced by style edits

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-56-exercise-02-review-workshop --single-branch https://github.com/angularWorkshop/go.git answer-topic-56-exercise-02-review-workshop
cd answer-topic-56-exercise-02-review-workshop
```

```sh
go version
go build ./...
go test -race -count=1 ./...
```

`-race` needs a supported Go/C toolchain with CGO enabled.

This runs only the checks shipped in this branch. It does not replace the full course checks.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
