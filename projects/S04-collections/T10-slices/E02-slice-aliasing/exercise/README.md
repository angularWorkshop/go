# When two slices share data

The starter returns the same slice instead of a clone, so changing the result also changes the source data.

A clone and a prefix live in their own storage, and nil stays nil.

Изменяй только main.go. Публичное соглашение: CloneSeats(values []int) []int; FirstSeats(values []int, n int) ([]int, error).
Edit only main.go. Public agreement: CloneSeats(values []int) []int; FirstSeats(values []int, n int) ([]int, error).

```text
[4 7 2] [99 7]
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
