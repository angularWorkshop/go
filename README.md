# Saving files inside the workspace

**S07-T20-E02 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/a22091ee-9b5f-47e9-94f5-e10edbdaa7e2/exercise/c87db6d1-e587-4e64-99cd-9bf2ad48b717) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-20-exercise-02-safe-files) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-20-exercise-02-safe-files) · [Русский](README.ru.md)

## What you will do

Edit only files.go. Other files and trusted checks are supplied. Commands: gofmt -w files.go; go test -count=1 ./... . Go 1.27.4, no network. Filesystem checks use only their own temporary directories.

This project is not connected to the website native browser runner yet. Local execution is not proof of website integration.

[Original task notes](TASK.md)

## Project files

- Edit only: `files.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch lesson-topic-20-exercise-02-safe-files --single-branch https://github.com/angularWorkshop/go.git lesson-topic-20-exercise-02-safe-files
cd lesson-topic-20-exercise-02-safe-files
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
