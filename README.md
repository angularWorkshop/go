# Defining an image and release checks

**S16-T52-E01 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/daec8187-1a0e-436c-8876-1488fc5401ad/exercise/ea817e4f-2edb-478c-bf70-b5744662e0ff) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-52-exercise-01-container-and-ci) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-52-exercise-01-container-and-ci) · [Русский](README.ru.md)

## What you will do

Starter: compiles, but trusted delivery assertions fail.

Edit only Dockerfile, .dockerignore, ci.sh. All Go sources, dependency pins and tests are provided. main.go is a deliberately narrow PostgreSQL catalogue slice, not the full authenticated API. It exposes GET /healthz, /readyz and /api/v1/rooms; it does not promise filters or booking writes.

Local commands in a provisioned native environment: go build ./...; go vet ./...; go test -count=1 ./...; go test -race -count=1 ./...; go test -tags=integration -count=1 ./.... DATABASE_URL must identify the disposable fixture for integration; missing infrastructure fails, never skips.

[Original task notes](TASK.md)

## Project files

- Edit only: `Dockerfile`, `.dockerignore`, `ci.sh`.
- Related files and checks: `app_test.go`, `go.mod`, `integration_test.go`, `lesson_test.go`, `main.go`.
- Go version: `1.27.4`. Check it with `go version`.

## What to check in the result

- secrets stay out of image layers and build arguments
- the runtime does not run as root
- the image is really built by a dedicated check or its status is explicitly marked not run

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch lesson-topic-52-exercise-01-container-and-ci --single-branch https://github.com/angularWorkshop/go.git lesson-topic-52-exercise-01-container-and-ci
cd lesson-topic-52-exercise-01-container-and-ci
```

```sh
go version
go build ./...
go test -tags integration -count=1 ./...
```

Some starter checks may fail until you implement the task. Start with the first clear mismatch against the task.

This runs only the checks shipped in this branch. It does not replace the full course checks.
