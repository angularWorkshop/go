# Returning a value and a found flag

Compiling starter with incomplete logic.

A zero price differs from absence through the returned flag.

Edit only main.go. Public agreement: PriceFor(code string) (int64, bool).

```text
CEDAR: 1299 true
ELM: 0 true
UNKNOWN: 0 false
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. The isolated server environment still requires integration; local installation is not claimed as the final product. Native Go checks do not establish browser or hosted runner readiness.
