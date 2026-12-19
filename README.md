# Verifying a password and returning a consistent login error

**S15-T45-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/095e544a-4113-45b6-b60f-cf9839740a14) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-45-exercise-02-login-verification) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-45-exercise-02-login-verification) · [Русский](README.ru.md)

## What you will do

`Authenticate` verifies a password for a registered user. It does not check roles or issue a session. Its job is to return the user on success and a shared external error on rejection.

## Project files

- Reference implementation: `login.go`.
- Related files and checks: `hash.go`, `store.go`, `register.go`, `session.go`, `go.mod`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference chooses the stored hash or `DummyHash`, calls `CompareHashAndPassword`, and returns the user only if the record exists and the password matches. This is not a guarantee about the latency of the entire HTTP request.

## What to check in the result

- A registered user who supplies the correct password gets their user record.
- A wrong password and an unknown login return `ErrInvalidCredentials`, with neither the password nor the stored record in the error.
- The library compares against `DummyHash` for an unknown user. A successful comparison against that dummy record must not allow login without a matching user.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-45-exercise-02-login-verification --single-branch https://github.com/angularWorkshop/go.git answer-topic-45-exercise-02-login-verification
cd answer-topic-45-exercise-02-login-verification
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.

For your own integration check, use a separate practice PostgreSQL database and the schema in `provided/schema.sql`. Do not connect the application database: the build command does not execute database queries.

[Original task notes](TASK.md)
