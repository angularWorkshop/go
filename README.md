# Reading EXPLAIN and choosing an index

**S13-T40-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/623b59cc-5257-4013-b17d-0c1ffd30c38a) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-40-exercise-02-indexes-explain) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-40-exercise-02-indexes-explain) · [Русский](README.ru.md)

## What you will do

Edit only index.sql. Setup and trusted checks are supplied. Execution requires a separate disposable PostgreSQL database, never production.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `index.sql`.
- Related files and checks: `provided/setup.sql`.

## Reading the solution

Compare `index.sql` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-40-exercise-02-indexes-explain --single-branch https://github.com/angularWorkshop/go.git answer-topic-40-exercise-02-indexes-explain
cd answer-topic-40-exercise-02-indexes-explain
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

Open `psql` against the practice DSN. Load the sample data from `provided/setup.sql` when needed; start with an empty practice database for schema-creation exercises. Run the relevant SQL file and compare rows, ordering, or constraints with the task.
