# Distinguishing liveness from readiness

**S16-T50-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/daec8187-1a0e-436c-8876-1488fc5401ad/exercise/49dfb4dc-a4c9-4c03-9154-d68e3269ddfb) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-50-exercise-02-metrics-and-readiness) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-50-exercise-02-metrics-and-readiness) · [Русский](README.ru.md)

## What you will do

This is the solution snapshot of S16-T50-E02. Edit only: main.go. Keep go.mod and trusted tests unchanged.

RoomBook keeps positive int64 IDs, integer BYN kopecks (priceCents), UTC half-open [start,end) intervals and stable ordering. These operations exercises do not redefine the domain.

Local verification is logic-only. PostgreSQL, race, authenticated browser, isolated image builds and release rehearsal require separate evidence. No production credentials, Docker socket or deployment access is authorized.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`, `lesson_test.go`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

This is the exercise snapshot of S16-T50-E02. Edit only: main.go. Keep go.mod and trusted tests unchanged.

RoomBook keeps positive int64 IDs, integer BYN kopecks (priceCents), UTC half-open [start,end) intervals and stable ordering. These operations exercises do not redefine the domain.

Local verification is logic-only. PostgreSQL, race, authenticated browser, isolated image builds and release rehearsal require separate evidence. No production credentials, Docker socket or deployment access is authorized.

## What to check in the result

- an unavailable database makes readiness 503
- liveness does not depend on unrelated external services
- no metric label per path with an arbitrary identifier

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-50-exercise-02-metrics-and-readiness --single-branch https://github.com/angularWorkshop/go.git answer-topic-50-exercise-02-metrics-and-readiness
cd answer-topic-50-exercise-02-metrics-and-readiness
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.
