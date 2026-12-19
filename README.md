# Registering users without storing passwords

**S15-T45-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7ea23cf8-f7bc-43b5-a1f8-2922659085cf/exercise/e931e38b-7d54-4cee-b0ce-203a11bc7973) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-45-exercise-01-registration-passwords) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-45-exercise-01-registration-passwords) · [Русский](README.ru.md)

## What you will do

This lesson separates account creation from password handling. `Register` owns the sequence of operations; `HashPassword` and the store handle their respective responsibilities.

## Project files

- Reference implementation: `register.go`.
- Related files and checks: `hash.go`, `store.go`, `go.mod`, `provided/schema.sql`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

The reference validates the username, calls `HashPassword`, and passes only the encoded result to `Store.Insert`. It returns errors unchanged.

## What to check in the result

- Reject a blank name and an overlong password before inserting a user.
- The spellings ` Anna ` and `anna` share the same uniqueness rule.
- Check that the practice table stores only the hash record, not the plaintext password.

## Running and checking the project

**Locally:** clone this branch. This exercise does not have an in-browser runner.

```sh
git clone --branch answer-topic-45-exercise-01-registration-passwords --single-branch https://github.com/angularWorkshop/go.git answer-topic-45-exercise-01-registration-passwords
cd answer-topic-45-exercise-01-registration-passwords
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.

For your own integration check, use a separate practice PostgreSQL database and the schema in `provided/schema.sql`. Do not connect the application database: the build command does not execute database queries.

[Original task notes](TASK.md)
