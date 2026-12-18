# Building a list with slices

The starter drops the third argument in BuildSeats and adds indexes instead of values in SumSeats.

A slice stores elements and the sum reads elements, not indexes.

Изменяй только main.go. Публичное соглашение: BuildSeats(first, second, extra int) []int; SumSeats(values []int) int.
Edit only main.go. Public agreement: BuildSeats(first, second, extra int) []int; SumSeats(values []int) int.

```text
[4 7 2] 13
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
