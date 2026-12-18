# Extracting a price calculation into a function

Compiling starter with incomplete logic.

Parameters receive values and the returned price stays separate from printing.

Edit only main.go. Public agreement: TotalPrice(rateCents int64, hours int) int64.

```text
Cost kopecks: 3897
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. The isolated server environment still requires integration; local installation is not claimed as the final product. Native Go checks do not establish browser or hosted runner readiness.
