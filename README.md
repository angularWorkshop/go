# Combining multiple queries in a transaction

S14-T43-E01 · Starter project

[Lesson](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/fca4fd6f-9d05-41a6-a7f1-5c09467d8b69) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-43-exercise-01-transactions) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-43-exercise-01-transactions)

## Local setup

Check out this branch locally and use the Go version declared in `go.mod`.

Set `EDUTEC_TEST_DSN` for an isolated local PostgreSQL 17 instance. Tests may change schema and data. Do not use an application database or real data. The practice schema is included.

`go test -tags integration -race ./...`

The starter can fail some tests until you implement the task. The lesson gives the contract and inputs.

[Project instructions](TASK.md)
