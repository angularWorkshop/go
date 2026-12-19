# Bounding request bodies and returning consistent errors

**S09-T26-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/928e79ad-610b-493d-8521-8042cf5cc3d5/exercise/49b3a5f2-dc7a-49d5-a0ff-60254551b3ff) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-26-exercise-02-error-responses) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-26-exercise-02-error-responses) · [Русский](README.ru.md)

## What you will do

Preserve body-limit and media-type errors in a consistent JSON envelope.

Edit only lesson.go; provided checks do not replace the environment’s trusted assessment.

This educational API has no authorization. Do not expose it to the internet. Checks are local; the native browser runner is not connected yet.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `lesson.go`.
- Related files and checks: `go.mod`, `lesson_test.go`, `main.go`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `lesson.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-26-exercise-02-error-responses --single-branch https://github.com/angularWorkshop/go.git answer-topic-26-exercise-02-error-responses
cd answer-topic-26-exercise-02-error-responses
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.
