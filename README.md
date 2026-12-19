# Measuring time and allocations honestly

**S17-T55-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/3c7062c2-d38e-4dcc-ba73-fc171f1d839d/exercise/f41d8acc-d53e-432b-b846-e173bc7edc73) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-55-exercise-01-benchmarks) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-55-exercise-01-benchmarks) · [Русский](README.ru.md)

## What you will do

Independent native Go module. Local verification is not a published GO_ADVANCED runner.

Allowed files and manual criteria are listed in practice-contract.json. The author verifier installs trusted tests; student tests are not trusted.

The environment syntax above targets the pinned container POSIX shell. Host Go does not replace pinned proof.

From the authoring root:

Implement both JSON serializers without dropping work. Run BenchmarkEncodeRooms on 0, 10, and 1000 rooms with repeated measurements and allocation reporting. Interpret output without fixed thresholds.

Each JSON object has exactly id, name, capacity, priceCents, even at zero price. Never expose NameKey or Equipment. Legal JSON whitespace is allowed. Read evidence/interpretation.en.md after the real repeated benchmark.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`, `lesson_test.go`.
- Go version: `1.23.0`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## What to check in the result

- Both serializers produce semantically identical JSON
- The measurement really ran and is recorded
- The check requires no exact nanoseconds-per-operation number

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-55-exercise-01-benchmarks --single-branch https://github.com/angularWorkshop/go.git answer-topic-55-exercise-01-benchmarks
cd answer-topic-55-exercise-01-benchmarks
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
