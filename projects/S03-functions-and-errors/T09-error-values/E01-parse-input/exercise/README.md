# Parsing a number and handling errors

Compiling starter with incomplete logic.

Return parsing errors without mixing them with capacity policy.

Edit only main.go. Public agreement: ParseCapacity(raw string) (int, error).

```text
Capacity: 24
Invalid: true
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. The isolated server environment still requires integration; local installation is not claimed as the final product. Native Go checks do not establish browser or hosted runner readiness.
