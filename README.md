# Extracting an algorithm with type parameters

**S17-T53-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/5610491c-972b-449b-8d6b-bd72b4b86ecc) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-53-exercise-01-type-parameters) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-53-exercise-01-type-parameters) · [Русский](README.ru.md)

## What you will do

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

Implement Contains and stable Deduplicate for comparable elements. Preserve input ownership. Compile the separate invalid slice example only as a negative probe.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`, `lesson_test.go`.
- Go version: `1.23.0`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- The same algorithm is checked for int and for string
- A type without equality is rejected by the comparable constraint
- The implementation does not bypass type checking with interface{} or reflect

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-53-exercise-01-type-parameters --single-branch https://github.com/angularWorkshop/go.git answer-topic-53-exercise-01-type-parameters
cd answer-topic-53-exercise-01-type-parameters
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
