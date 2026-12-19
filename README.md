# Validating an access JWT and its session

**S15-T46-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/dcd9ec36-bae2-4897-8917-5b58034bebec) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-46-exercise-02-jwt-validation) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-46-exercise-02-jwt-validation) · [Русский](README.ru.md)

## What you will do

A valid JWT signature and an active session are separate checks. Verifying the signature and claims does not replace checking revocation in the store.

## Project files

- Reference implementation: `verify.go`.
- Related files and checks: `database_test.go`, `family_test.go`, `go.mod`, `jwt_test.go`, `review_policy_test.go`, `schema.sql`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference uses the pinned JWT library and permitted signing algorithm, then checks session ownership, expiry, and family activity.

## What to check in the result

- Reject a mismatched `iss` or `aud`, or an expired `exp`.
- The subject in `sub` must be the owner of the session identified by `sid`.
- The same correctly signed token must receive `401` after its test session family is disabled.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-46-exercise-02-jwt-validation --single-branch https://github.com/angularWorkshop/go.git answer-topic-46-exercise-02-jwt-validation
cd answer-topic-46-exercise-02-jwt-validation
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
