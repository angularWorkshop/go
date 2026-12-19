# Protecting uniqueness and integrity in the database

**S13-T40-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/9fce92f8-4439-4cfb-87c2-bb4d0c0c35ea) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-40-exercise-01-uniqueness-and-checks) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-40-exercise-01-uniqueness-and-checks) · [Русский](README.ru.md)

## What you will do

Edit only constraints.sql. Setup and trusted checks are supplied. Execution requires a separate disposable PostgreSQL database, never production.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `constraints.sql`.
- Related files and checks: `provided/setup.sql`.

## Reading the solution

Compare `constraints.sql` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-40-exercise-01-uniqueness-and-checks --single-branch https://github.com/angularWorkshop/go.git answer-topic-40-exercise-01-uniqueness-and-checks
cd answer-topic-40-exercise-01-uniqueness-and-checks
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

Open `psql` against the practice DSN. Load the sample data from `provided/setup.sql` when needed; start with an empty practice database for schema-creation exercises. Run the relevant SQL file and compare rows, ordering, or constraints with the task.
