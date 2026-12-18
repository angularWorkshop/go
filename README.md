# Workshop: proving guarantees with two connections

S14-T44-E02 · Starter project

[Lesson](https://courses.edutec.it.com/go/section/4cfb6be3-d7f6-4259-b054-473b4258b678/exercise/40c8e86e-34f5-43c1-9be1-eceb36a0b7a8) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-44-exercise-02-db-concurrency-workshop) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-44-exercise-02-db-concurrency-workshop)

## Local setup

Check out this branch locally and use the Go version declared in `go.mod`.

Set `EDUTEC_TEST_DSN` for an isolated local PostgreSQL 17 instance. Tests may change schema and data. Do not use an application database or real data. The practice schema is included.

`go test -tags integration -race ./...`

The starter can fail some tests until you implement the task. The lesson gives the contract and inputs.

[Project instructions](TASK.md)
