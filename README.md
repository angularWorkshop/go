# Preparing a release, checks and rollback

**S16-T52-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/daec8187-1a0e-436c-8876-1488fc5401ad/exercise/100c0b85-6805-4c38-907a-145a0fdcafeb) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-52-exercise-02-release-and-rollback) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-52-exercise-02-release-and-rollback) · [Русский](README.ru.md)

## What you will do

Reference: intended to pass trusted assertions and the local author rehearsal.

Edit only release-plan.json, expand.sql. All Go sources, dependency pins and tests are provided. main.go is a deliberately narrow PostgreSQL catalogue slice, not the full authenticated API. It exposes GET /healthz, /readyz and /api/v1/rooms; it does not promise filters or booking writes.

Local commands in a provisioned native environment: go build ./...; go vet ./...; go test -count=1 ./...; go test -race -count=1 ./...; go test -tags=integration -count=1 ./.... DATABASE_URL must identify the disposable fixture for integration; missing infrastructure fails, never skips.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `release-plan.json`, `expand.sql`.
- Related files and checks: `app_test.go`, `Dockerfile`, `go.mod`, `integration_test.go`, `lesson_test.go`, `main.go`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `release-plan.json`, `expand.sql` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

Starter: compiles, but trusted delivery assertions fail.

Edit only release-plan.json, expand.sql. All Go sources, dependency pins and tests are provided. main.go is a deliberately narrow PostgreSQL catalogue slice, not the full authenticated API. It exposes GET /healthz, /readyz and /api/v1/rooms; it does not promise filters or booking writes.

Local commands in a provisioned native environment: go build ./...; go vet ./...; go test -count=1 ./...; go test -race -count=1 ./...; go test -tags=integration -count=1 ./.... DATABASE_URL must identify the disposable fixture for integration; missing infrastructure fails, never skips.

## What to check in the result

- the previous version is restored on the staging environment
- the migration is compatible with the chosen rollback
- the report contains commands and observed results, not only promises

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-52-exercise-02-release-and-rollback --single-branch https://github.com/angularWorkshop/go.git answer-topic-52-exercise-02-release-and-rollback
cd answer-topic-52-exercise-02-release-and-rollback
```

```sh
go version
go build ./...
go test -tags integration -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.
