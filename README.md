# Revoking a session during a concurrent refresh

S15-T48-E02 · Starter project

[Lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/35ec8f99-e6f0-48c6-959f-8ab633173a38) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-48-exercise-02-logout-races) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-48-exercise-02-logout-races)

## Local setup

Check out this branch locally and use the Go version declared in `go.mod`.

Set `EDUTEC_TEST_DSN` for an isolated local PostgreSQL 17 instance. Tests may change schema and data. Do not use an application database or real data. The practice schema is included.

`go test -tags integration -race ./...`

The starter can fail some tests until you implement the task. The lesson gives the contract and inputs.

[Project instructions](TASK.md)
