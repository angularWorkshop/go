# Distinguishing a missing key from a zero value

The starter decides that a key exists only when its value is non-zero and never removes anything.

A map stores values by key, and a second result reports whether the key exists.

Изменяй только main.go. Публичное соглашение: CountFloors(floors []int) map[int]int; FloorCount(counts map[int]int, floor int) (int, bool); RemoveFloor(counts map[int]int, floor int).
Edit only main.go. Public agreement: CountFloors(floors []int) map[int]int; FloorCount(counts map[int]int, floor int) (int, bool); RemoveFloor(counts map[int]int, floor int).

```text
2 true
0 false
```
