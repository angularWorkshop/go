# Routing methods and paths with ServeMux

**S09-T25-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/928e79ad-610b-493d-8521-8042cf5cc3d5/exercise/0d3eef6e-7685-426c-a3f2-4a038adba217) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-25-exercise-02-mux-and-paths) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-25-exercise-02-mux-and-paths) · [Русский](README.ru.md)

## What you will do

Dispatch requests by method and path with ServeMux and validate path IDs.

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
git clone --branch answer-topic-25-exercise-02-mux-and-paths --single-branch https://github.com/angularWorkshop/go.git answer-topic-25-exercise-02-mux-and-paths
cd answer-topic-25-exercise-02-mux-and-paths
```

```sh
go version
go build ./...
go test -count=1 ./...
```

This runs only the checks shipped in this branch. It does not replace the full course checks.
