# Passing a calculation rule as a function

Compiling starter with incomplete logic.

Pass a rule, call it once, and preserve independent closures.

Edit only main.go. Public agreement: ApplyPrice(rate int64, transform func(int64) int64) int64; DoublePrice(rate int64) int64; WithDiscount(discount int64) func(int64) int64.

```text
Double: 2000
Discount: 800
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. The isolated server environment still requires integration; local installation is not claimed as the final product. Native Go checks do not establish browser or hosted runner readiness.
