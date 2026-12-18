# What gets copied when passing a struct

The starter returns the same Room, so both sides share one Equipment array and change together.

Copying scalars does not copy the slice array: independence has to be created on purpose.

Изменяй только main.go. Публичное соглашение: CloneRoom(room Room) Room.
Edit only main.go. Public agreement: CloneRoom(room Room) Room.

```text
Cedar [screen] Pine [board]
```
