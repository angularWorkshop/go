# When := creates the wrong variable

Compiling starter with incomplete logic.

Repair shadowing of the final price while preserving both branches.

Edit only main.go. Public agreement: DiscountPrice(rateCents int64, discountCents int64, eligible bool) int64.

```text
Discounted: 800
Regular: 1000
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. The isolated server environment still requires integration; local installation is not claimed as the final product. Native Go checks do not establish browser or hosted runner readiness.
