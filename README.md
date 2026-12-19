# Preventing changes to another user’s booking

**S15-T47-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/77c889d7-f160-424e-9973-fd20be72a241) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-47-exercise-01-ownership-and-roles) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-47-exercise-01-ownership-and-roles) · [Русский](README.ru.md)

## What you will do

Booking access comes from the verified session and the existing record. A request-body field cannot change the owner or grant access to another user's booking.

## Project files

- Reference implementation: `access.go`.
- Related files and checks: `session.go`, `bookings.go`, `access_test.go`, `database_test.go`, `go.mod`, `schema.sql`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference checks the session first, authorizes against the existing record, and preserves `Booking.UserID` when cancelling.

## What to check in the result

- Compare reads by the owner, an admin, and another user.
- A missing booking and another user's booking return the same `ErrBookingNotFound` without owner details.
- A successful cancellation updates status and version; a repeat returns `ErrAlreadyCancelled`.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-47-exercise-01-ownership-and-roles --single-branch https://github.com/angularWorkshop/go.git answer-topic-47-exercise-01-ownership-and-roles
cd answer-topic-47-exercise-01-ownership-and-roles
```

For SQL work, use a **separate PostgreSQL 17 practice database** with no real data. `EDUTEC_TEST_DSN` must point only to that database: checks may write to or reset its practice tables.

```sh
go version
go build ./...
go test -race -count=1 ./...
```

`-race` needs a supported Go/C toolchain with CGO enabled.

This runs only the checks shipped in this branch. It does not replace the full course checks.

[Original task notes](TASK.md)
