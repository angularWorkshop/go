# Keeping secrets out of Git, responses and logs

**S16-T49-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/daec8187-1a0e-436c-8876-1488fc5401ad/exercise/cf32b4aa-9a78-4b1d-995d-36bbed0e8be0) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-49-exercise-02-secrets-and-logs) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-49-exercise-02-secrets-and-logs) · [Русский](README.ru.md)

## What you will do

This is the solution snapshot of S16-T49-E02. Edit only: main.go, .env.example. Keep go.mod and trusted tests unchanged.

RoomBook keeps positive int64 IDs, integer BYN kopecks (priceCents), UTC half-open [start,end) intervals and stable ordering. These operations exercises do not redefine the domain.

Local verification is logic-only. PostgreSQL, race, authenticated browser, isolated image builds and release rehearsal require separate evidence. No production credentials, Docker socket or deployment access is authorized.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`, `.env.example`.
- Related files and checks: `go.mod`, `lesson_test.go`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go`, `.env.example` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

This is the exercise snapshot of S16-T49-E02. Edit only: main.go, .env.example. Keep go.mod and trusted tests unchanged.

RoomBook keeps positive int64 IDs, integer BYN kopecks (priceCents), UTC half-open [start,end) intervals and stable ordering. These operations exercises do not redefine the domain.

Local verification is logic-only. PostgreSQL, race, authenticated browser, isolated image builds and release rehearsal require separate evidence. No production credentials, Docker socket or deployment access is authorized.

## What to check in the result

- The report masks the database password, access key and refresh token
- .env.example contains only clearly unusable values
- The disclosure action describes revoking and rotating the value

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-49-exercise-02-secrets-and-logs --single-branch https://github.com/angularWorkshop/go.git answer-topic-49-exercise-02-secrets-and-logs
cd answer-topic-49-exercise-02-secrets-and-logs
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.
