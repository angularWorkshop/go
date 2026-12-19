# Joining bookings with room names

**S13-T38-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/725fd33e-b405-4683-8874-814724e4370c) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-38-exercise-02-joins) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-38-exercise-02-joins) · [Русский](README.ru.md)

## What you will do

Edit only bookings.sql, rooms.sql. Setup and trusted checks are supplied. Execution requires a separate disposable PostgreSQL database, never production.

[Original task notes](TASK.md)

## Project files

- Reference implementation: `bookings.sql`, `rooms.sql`.
- Related files and checks: `provided/setup.sql`.

## Reading the solution

Compare `bookings.sql`, `rooms.sql` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-38-exercise-02-joins --single-branch https://github.com/angularWorkshop/go.git answer-topic-38-exercise-02-joins
cd answer-topic-38-exercise-02-joins
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

Open `psql` against the practice DSN. Load the sample data from `provided/setup.sql` when needed; start with an empty practice database for schema-creation exercises. Run the relevant SQL file and compare rows, ordering, or constraints with the task.
