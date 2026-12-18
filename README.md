# Separating CORS, CSRF and rate limits

S15-T47-E02 · Starter project

[Lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/883dd991-7f71-4f84-934c-e176f335aa8e) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-47-exercise-02-csrf-cors-limits) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-47-exercise-02-csrf-cors-limits)

## Local setup

Check out this branch locally and use the Go version declared in `go.mod`.

Set `EDUTEC_TEST_DSN` for an isolated local PostgreSQL 17 instance. Tests may change schema and data. Do not use an application database or real data. The practice schema is included.

`go test -tags integration ./...`

The starter can fail some tests until you implement the task. The lesson gives the contract and inputs.

[Project instructions](TASK.md)
