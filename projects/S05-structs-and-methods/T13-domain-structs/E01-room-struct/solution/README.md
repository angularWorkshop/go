# Replacing parallel lists with Room

The starter accepts every room in FilterRooms, skips the range checks in NewRoom and drops NameKey.

A room is a value with named fields, and validation decides whether that value means anything.

Изменяй только main.go. Публичное соглашение: Room; NewRoom(id int64, rawName string, capacity int, priceCents int64) (Room,error); FilterRooms(rooms []Room, minSeats int) []Room.
Edit only main.go. Public agreement: Room; NewRoom(id int64, rawName string, capacity int, priceCents int64) (Room,error); FilterRooms(rooms []Room, minSeats int) []Room.

```text
Cedar cedar 8 199 <nil>
1
```

Full input ranges and constraints: ../theory.en.md and ../practice-contract.json. go.mod and the harness are provided infrastructure. In the embedded terminal: npm run run for output, npm run format for gofmt, npm test for checks. Saved source is automatically rechecked.

Native direct tests: ../trusted-tests/lesson_test.go. Native Go checks do not establish browser or hosted runner readiness.
