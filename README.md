# Checking compatibility with the declared Go version

**S17-T54-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/e5927d9c-b1af-45d0-83c2-8f0321eff63a) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-54-exercise-02-version-awareness) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-54-exercise-02-version-awareness) · [Русский](README.ru.md)

## What you will do

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

Repair CheckLanguage and compat/go.mod. Keep the range-function source, state Go 1.23 as its minimum, and build the actual nested module with the pinned offline toolchain.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`, `compat/go.mod`.
- Related files and checks: `go.mod`, `lesson_test.go`.
- Go version: `1.23.0`. Check it with `go version`.

## Reading the solution

Compare `main.go`, `compat/go.mod` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- The minimum language version is stated honestly
- The build is verified with the pinned offline toolchain
- Another version was not fetched from the network just to get a green result

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-54-exercise-02-version-awareness --single-branch https://github.com/angularWorkshop/go.git answer-topic-54-exercise-02-version-awareness
cd answer-topic-54-exercise-02-version-awareness
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
