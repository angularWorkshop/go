# Filtering and sorting without changing the input

The starter returns the input slice with no filtering or sorting, so the result shares storage with the input.

The filter builds a new slice and slices.Sort orders numbers by value.

Изменяй только main.go. Публичное соглашение: FilterSeats(values []int, minSeats int) []int.
Edit only main.go. Public agreement: FilterSeats(values []int, minSeats int) []int.

```text
[8 8 12]
[12 4 8 8]
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
