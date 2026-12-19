# Reading and changing rows with SQL

**S13-T37-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/b3cb57b6-a84e-45b4-a790-aa2448c80594) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-37-exercise-02-select-and-change) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-37-exercise-02-select-and-change) · [Русский](README.ru.md)

## What you will do

and edit the four SQL files. Assessment runs update, insert, list, delete twice, then list again. Setup and trusted checks are provided. Every candidate gets a fresh disposable database; production is never used.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `update.sql`, `insert.sql`, `delete.sql`, `list.sql`.
- Related files and checks: `provided/setup.sql`.

## Reading the solution

Compare `update.sql`, `insert.sql`, `delete.sql`, `list.sql` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-37-exercise-02-select-and-change --single-branch https://github.com/angularWorkshop/go.git answer-topic-37-exercise-02-select-and-change
cd answer-topic-37-exercise-02-select-and-change
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

Open `psql` against the practice DSN. Load the sample data from `provided/setup.sql` when needed; start with an empty practice database for schema-creation exercises. Run the relevant SQL file and compare rows, ordering, or constraints with the task.
