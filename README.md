# Checking ownership, revocation and invalid input

S18-T58-E02 · Reference solution

[Lesson](https://courses.edutec.it.com/go/section/2da3c908-fd71-4d36-a288-5b3e3cab85e0/exercise/4f442123-0fcd-414a-a81c-4477a9dd5c54) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-58-exercise-02-final-auth-security) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-58-exercise-02-final-auth-security)

## Local setup

Check out this branch locally and use the Go version declared in `go.mod`.

Set `EDUTEC_TEST_DSN` for an isolated local PostgreSQL 17 instance. Tests may change schema and data. Do not use an application database or real data. The practice schema is included.

`go build ./...`

For an output task, run `go run .` after editing and compare its output with the lesson.

The local command covers only the checks included here. Follow the lesson for Docker, profiling and full capstone requirements.

[Project instructions](TASK.md)
