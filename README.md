# A monthly report with correct date boundaries

**S13-T39-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/abd07ac0-5ea4-4a5a-85ca-c470e40ef614/exercise/da55ffc9-3f82-46c4-8032-55dddcc82f6f) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-39-exercise-02-period-and-pagination) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-39-exercise-02-period-and-pagination) · [Русский](README.ru.md)

## What you will do

The query returns one page of December bookings. Filter by the period first, define a stable order, and only then apply pagination.

## Project files

- Reference implementation: `query.sql`.
- Related files and checks: `provided/setup.sql`.

## Reading the solution

The reference uses a half-open date range, orders by `starts_at, id`, and applies `LIMIT` and `OFFSET` to the filtered rows.

## What to check in the result

- The first instant of December is included; the first instant of January is excluded.
- Use `id` to break ties when two bookings have the same start time.
- Check against the sample data in `provided/setup.sql`, not an application database.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-39-exercise-02-period-and-pagination --single-branch https://github.com/angularWorkshop/go.git answer-topic-39-exercise-02-period-and-pagination
cd answer-topic-39-exercise-02-period-and-pagination
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

Open `psql` against the practice DSN. Load the sample data from `provided/setup.sql` when needed; start with an empty practice database for schema-creation exercises. Run the relevant SQL file and compare rows, ordering, or constraints with the task.

[Original task notes](TASK.md)
