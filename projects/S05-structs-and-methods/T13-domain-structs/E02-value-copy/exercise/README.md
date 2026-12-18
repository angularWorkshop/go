# What gets copied when passing a struct

The starter returns the same Room, so both sides share one Equipment array and change together.

Copying scalars does not copy the slice array: independence has to be created on purpose.

Изменяй только main.go. Публичное соглашение: CloneRoom(room Room) Room.
Edit only main.go. Public agreement: CloneRoom(room Room) Room.

```text
Cedar [screen] Pine [board]
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
