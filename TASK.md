# Passing an address to update a room

The starter writes the name before validating it and never checks a nil receiver.

A pointer receiver method changes the caller room, but only after the name has passed the check.

Изменяй только main.go. Публичное соглашение: RenameRoom(room *Room, name string) error.
Edit only main.go. Public agreement: RenameRoom(room *Room, name string) error.

```text
СОСНА сосна <nil>
```
