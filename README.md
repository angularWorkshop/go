# Applying migrations once and detecting drift

S14-T42-E01 · Starter project

[Lesson](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/0768a6f7-f0d5-4dca-869b-1e32064e2608) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-42-exercise-01-migration-runner) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-42-exercise-01-migration-runner)

## Local setup

Check out this branch locally and use the Go version declared in `go.mod`.

Set `EDUTEC_TEST_DSN` for an isolated local PostgreSQL 17 instance. Tests may change schema and data. Do not use an application database or real data. The practice schema is included.

`go test -tags integration -race ./...`

The starter can fail some tests until you implement the task. The lesson gives the contract and inputs.

[Project instructions](TASK.md)
