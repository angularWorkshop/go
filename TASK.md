# Missing values versus zero values

The starter treats zero as absent, skips price validation and returns the same room.

A pointer field tells absent from zero, and validating before applying makes a patch atomic.

Изменяй только main.go. Публичное соглашение: RoomPatch { Capacity *int; PriceCents *int64 }; ApplyPatch(room Room, patch RoomPatch) (Room,error).
Edit only main.go. Public agreement: RoomPatch { Capacity *int; PriceCents *int64 }; ApplyPatch(room Room, patch RoomPatch) (Room,error).

```text
199 0 8 <nil>
```
