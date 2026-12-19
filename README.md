# Passing a calculation rule as a function

**S03-T08-E02 · Reference solution**

[Edutec lesson](https://courses.edutec.it.com/go/section/7f69c623-ae30-4e83-b3d3-a7b247b67fa5/exercise/c0b4d5d5-6f64-4af3-8e62-316c49fb8c76) · [Starter](https://github.com/angularWorkshop/go/tree/lesson-topic-08-exercise-02-callbacks-and-closures) · [Solution](https://github.com/angularWorkshop/go/tree/answer-topic-08-exercise-02-callbacks-and-closures) · [Русский](README.ru.md)

## What you will do

One accepted reference implementation.

Pass a rule, call it once, and preserve independent closures.

Edit only main.go. Public agreement: ApplyPrice(rate int64, transform func(int64) int64) int64; DoublePrice(rate int64) int64; WithDiscount(discount int64) func(int64) int64.

```text
Double: 2000
Discount: 800
```

[Original task notes](TASK.md)

## Project files

- Reference implementation: `main.go`.
- Related files and checks: `go.mod`.
- Go version: `1.27.4`. Check it with `go version`.

## Reading the solution

Compare `main.go` against the starter first. The support files define the task boundary; you should not have to rewrite them to reach the same result.

Compiling starter with incomplete logic.

Pass a rule, call it once, and preserve independent closures.

Edit only main.go. Public agreement: ApplyPrice(rate int64, transform func(int64) int64) int64; DoublePrice(rate int64) int64; WithDiscount(discount int64) func(int64) int64.

```text
Double: 2000
Discount: 800
```

## Running and checking the project

**In the browser:** open the lesson workspace. In its terminal, `npm run run` runs the code, `npm test` checks the exercise, and `npm run format` formats the Go file. You do not need to install Node.js on your computer.

```sh
git clone --branch answer-topic-08-exercise-02-callbacks-and-closures --single-branch https://github.com/angularWorkshop/go.git answer-topic-08-exercise-02-callbacks-and-closures
cd answer-topic-08-exercise-02-callbacks-and-closures
```

```sh
go version
go build ./...
```

This branch ships no public Go tests. `go build` checks compilation, not behaviour; compare the result against the lesson scenario. The full test suite is not part of this public project.
