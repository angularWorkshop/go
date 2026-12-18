# Missing values versus zero values

The starter treats zero as absent, skips price validation and returns the same room.

A pointer field tells absent from zero, and validating before applying makes a patch atomic.

Изменяй только main.go. Публичное соглашение: RoomPatch { Capacity *int; PriceCents *int64 }; ApplyPatch(room Room, patch RoomPatch) (Room,error).
Edit only main.go. Public agreement: RoomPatch { Capacity *int; PriceCents *int64 }; ApplyPatch(room Room, patch RoomPatch) (Room,error).

```text
199 0 8 <nil>
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
