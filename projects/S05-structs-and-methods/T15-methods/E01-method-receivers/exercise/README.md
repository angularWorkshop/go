# Choosing a value or pointer receiver

The starter declares the setter with a value receiver, so the update is lost in the copy.

The receiver decides whether a method reads the room or changes it.

Изменяй только main.go. Публичное соглашение: (Room).Label() string; (*Room).SetCapacity(capacity int) error.
Edit only main.go. Public agreement: (Room).Label() string; (*Room).SetCapacity(capacity int) error.

```text
Cedar: 8 seats
Cedar: 12 seats <nil>
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
