# Reading and writing a small iterator

**S17-T54-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/42970bbf-cdf5-4f02-a185-8d882d47a54d) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-54-exercise-01-iterators) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-54-exercise-01-iterators) · [Русский](README.ru.md)

## What you will do

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

Build RoomsSnapshot at call time, sort by ID, and stop immediately after yield returns false. Check both a direct callback and range with break.

Clone Equipment at creation AND at every yield. Mutating source or yielded equipment must not change later traversals. Preserve every canonical Room field, nil/empty equipment, sorted order and immediate stop.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`, `lesson_test.go`.
- Go version: `1.23.0`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- Iteration stops immediately after break
- The iterator result matches the slice-based variant
- The iterator does not expose mutable internal state

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-54-exercise-01-iterators --single-branch https://github.com/angularWorkshop/go.git answer-topic-54-exercise-01-iterators
cd answer-topic-54-exercise-01-iterators
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
