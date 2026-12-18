# Passing an address to update a room

The starter writes the name before validating it and never checks a nil receiver.

A pointer receiver method changes the caller room, but only after the name has passed the check.

Изменяй только main.go. Публичное соглашение: RenameRoom(room *Room, name string) error.
Edit only main.go. Public agreement: RenameRoom(room *Room, name string) error.

```text
СОСНА сосна <nil>
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
