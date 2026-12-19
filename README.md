# Creating a table and understanding NULL

**S13-T37-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/c96856ed-ef2b-4b38-8b97-e30ea8617a1c) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-37-exercise-01-tables-types-nulls) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-37-exercise-01-tables-types-nulls) · [Русский](README.ru.md)

## What you will do

Edit only schema.sql after reading theory.en.md. This task needs a fresh temporary PostgreSQL database, never a production database. Connection and trusted checks belong to the environment. No fake Go program is required for a SQL assignment.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `schema.sql`.
- Related files and checks: `provided/setup.sql`.

## Reading the solution

Compare `schema.sql` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-37-exercise-01-tables-types-nulls --single-branch https://github.com/angularWorkshop/go.git answer-topic-37-exercise-01-tables-types-nulls
cd answer-topic-37-exercise-01-tables-types-nulls
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

Open `psql` against the practice DSN. Load the sample data from `provided/setup.sql` when needed; start with an empty practice database for schema-creation exercises. Run the relevant SQL file and compare rows, ordering, or constraints with the task.
