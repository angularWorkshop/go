# When an ordinary function is better

**S17-T53-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/ac04edd8-94da-465f-a1f0-1b92c4f9a367) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-53-exercise-02-generic-boundaries) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-53-exercise-02-generic-boundaries) · [Русский](README.ru.md)

## What you will do

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

Repair the concrete FindRoom and RoomIDs API. Preserve first-match lookup, all fields, the missing flag, and stable unique identifiers. Explain why key/codec/repository parameters are unnecessary.

Preserve ID, Name, NameKey, Capacity, PriceCents and Equipment. Clone Equipment for each found result; test mutations in both directions. Remove the starter Catalog key/codec/filter machinery; keep reusable list equality private.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`, `lesson_test.go`.
- Go version: `1.23.0`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- Catalog behavior is unchanged after the simplification
- The public API asks for no extra type parameters
- The explanation names the specific complexity that was removed

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-53-exercise-02-generic-boundaries --single-branch https://github.com/angularWorkshop/go.git answer-topic-53-exercise-02-generic-boundaries
cd answer-topic-53-exercise-02-generic-boundaries
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
