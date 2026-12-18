# Deduplicating while preserving order

The starter returns the whole input slice: duplicates remain and changing the result changes the input.

The key drives comparison while the first written form stays visible.

Изменяй только main.go. Публичное соглашение: UniqueNames(values []string) []string.
Edit only main.go. Public agreement: UniqueNames(values []string) []string.

```text
["Cedar" "СОСНА"]
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
