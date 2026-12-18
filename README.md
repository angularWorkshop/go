# Creating an opaque refresh token and a secure cookie

S15-T46-E01 · Starter project

[Lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/23e26fec-dc4f-4143-af38-9b93a115376a) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-46-exercise-01-session-storage) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-46-exercise-01-session-storage)

## Local setup

Check out this branch locally and use the Go version declared in `go.mod`.

Set `EDUTEC_TEST_DSN` for an isolated local PostgreSQL 17 instance. Tests may change schema and data. Do not use an application database or real data. The practice schema is included.

`go test -tags integration -race ./...`

The starter can fail some tests until you implement the task. The lesson gives the contract and inputs.

[Project instructions](TASK.md)
