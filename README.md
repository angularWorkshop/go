# Building an image and rehearsing rollback

S18-T59-E02 · Reference solution

[Lesson](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/ffb8c90c-0627-4e47-bb54-e6642a7624de) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-59-exercise-02-final-image-release) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-59-exercise-02-final-image-release)

## Local setup

Check out this branch locally and use the Go version declared in `go.mod`.

Set `EDUTEC_TEST_DSN` for an isolated local PostgreSQL 17 instance. Tests may change schema and data. Do not use an application database or real data. The practice schema is included.

`go build ./...`

For an output task, run `go run .` after editing and compare its output with the lesson.

The local command covers only the checks included here. Follow the lesson for Docker, profiling and full capstone requirements.

[Project instructions](TASK.md)
