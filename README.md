# Creating a room from a JSON request

**S09-T26-E01 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/928e79ad-610b-493d-8521-8042cf5cc3d5/exercise/22386e85-2dda-48aa-a50f-75446f3a8645) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-26-exercise-01-create-room-http) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-26-exercise-01-create-room-http) · [Русский](README.ru.md)

## What you will do

Decode one JSON object, validate it, and create a room only after all checks.

Edit only lesson.go; provided checks do not replace the environment’s trusted assessment.

This educational API has no authorization. Do not expose it to the internet. Checks are local; the native browser runner is not connected yet.

[Original task notes](TASK.md)

## Project files

- Edit only: `lesson.go`.
- Related files and checks: `go.mod`, `lesson_test.go`, `main.go`.
- Go version: `1.27.4`. Check it with `go version`.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch lesson-topic-26-exercise-01-create-room-http --single-branch https://github.com/angularWorkshop/go.git lesson-topic-26-exercise-01-create-room-http
cd lesson-topic-26-exercise-01-create-room-http
```

```sh
go version
go build ./...
go test -count=1 ./...
```

Some starter checks may fail until you implement the task. Start with the first clear mismatch against the task.

This runs only the checks shipped in this branch. It does not replace the full course checks.
