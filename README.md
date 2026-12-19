# Building an image and rehearsing rollback

**S18-T59-E02 · Starter project**

[Edutec lesson](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/ffb8c90c-0627-4e47-bb54-e6642a7624de) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-59-exercise-02-final-image-release) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-59-exercise-02-final-image-release) · [Русский](README.ru.md)

## What you will do

Theory, three hints, solution walkthrough, acceptance criteria and trusted tests live one directory above. README.ru.md is the Russian version. Never use a production DSN, real keys or credentials. This is prepared course code, not a public runner or published application.

[Original task notes](TASK.md)

## Project files

- Edit only: `Dockerfile`, `release.json`.
- Related files and checks: `cmd/server/main.go`, `go.mod`, `schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## What to check in the result

- The container runs as non-root
- Rollback is confirmed by requests to the stand
- Student code has no access to the main Docker socket

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch lesson-topic-59-exercise-02-final-image-release --single-branch https://github.com/angularWorkshop/go.git lesson-topic-59-exercise-02-final-image-release
cd lesson-topic-59-exercise-02-final-image-release
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.

Full environment, release, profiling, or failure scenarios require the setup described in the task. A successful local build does not establish those results.
