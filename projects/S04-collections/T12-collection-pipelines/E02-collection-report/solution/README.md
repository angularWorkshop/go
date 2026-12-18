# Practice: a consistent collection report

The starter returns the number of names instead of the selected count, a zero total, and the input slice as labels.

The report counts rows, seats, and labels from one selection of the data.

Изменяй только main.go. Публичное соглашение: CollectionReport(names []string, seats []int, minSeats int) (int, int, []string, error).
Edit only main.go. Public agreement: CollectionReport(names []string, seats []int, minSeats int) (int, int, []string, error).

```text
2 18 [Z] <nil>
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
