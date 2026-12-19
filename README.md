# When := creates the wrong variable

**S03-T08-E01 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/b705c587-9f4f-4e75-a316-c864cbbc3aa3) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-08-exercise-01-scope-and-shadowing) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-08-exercise-01-scope-and-shadowing) · [Русский](README.ru.md)

## What you will do

One accepted reference implementation.

Repair shadowing of the final price while preserving both branches.

Edit only main.go. Public agreement: DiscountPrice(rateCents int64, discountCents int64, eligible bool) int64.

```text
Discounted: 800
Regular: 1000
```

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

Compiling starter with incomplete logic.

Repair shadowing of the final price while preserving both branches.

Edit only main.go. Public agreement: DiscountPrice(rateCents int64, discountCents int64, eligible bool) int64.

```text
Discounted: 800
Regular: 1000
```

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-08-exercise-01-scope-and-shadowing --single-branch https://github.com/angularWorkshop/go.git answer-topic-08-exercise-01-scope-and-shadowing
cd answer-topic-08-exercise-01-scope-and-shadowing
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
