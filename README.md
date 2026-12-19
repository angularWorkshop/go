# Checking and updating dependencies safely

**S17-T56-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/d7d2808d-0e27-4a85-9ee1-8b598784ff5b) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-56-exercise-01-dependency-checks) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-56-exercise-01-dependency-checks) · [Русский](README.ru.md)

## What you will do

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

Update dependency/go.mod and dependency/go.sum consistently using the supplied local proxy. Set the dated offline review honestly. Run both consumer regressions; do not claim a live advisory lookup.

The trusted harness sets GOFLAGS=-modcacherw in its isolated temporary cache; consumer tests retain -mod=readonly. Wrong checksums must fail in Go itself. Successful TempDir cleanup is required.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `dependency/go.mod`, `dependency/go.sum`, `review.json`.
- Related files and checks: `dependency/consumer_test.go`, `go.mod`, `lesson_test.go`, `main.go`.
- Go version: `1.23.0`. Check it with `go version`.

## Reading the solution

Compare `dependency/go.mod`, `dependency/go.sum`, `review.json` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- The consumer's earlier scenarios stay green
- The package version and the checksums were updated consistently
- The report date is stated and the missing network lookup is not hidden

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-56-exercise-01-dependency-checks --single-branch https://github.com/angularWorkshop/go.git answer-topic-56-exercise-01-dependency-checks
cd answer-topic-56-exercise-01-dependency-checks
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
