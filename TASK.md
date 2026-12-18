# Choosing a value or pointer receiver

The starter declares the setter with a value receiver, so the update is lost in the copy.

The receiver decides whether a method reads the room or changes it.

Изменяй только main.go. Публичное соглашение: (Room).Label() string; (*Room).SetCapacity(capacity int) error.
Edit only main.go. Public agreement: (Room).Label() string; (*Room).SetCapacity(capacity int) error.

```text
Cedar: 8 seats
Cedar: 12 seats <nil>
```
