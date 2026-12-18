# Filtering and sorting without changing the input

The starter returns the input slice with no filtering or sorting, so the result shares storage with the input.

The filter builds a new slice and slices.Sort orders numbers by value.

Изменяй только main.go. Публичное соглашение: FilterSeats(values []int, minSeats int) []int.
Edit only main.go. Public agreement: FilterSeats(values []int, minSeats int) []int.

```text
[8 8 12]
[12 4 8 8]
```
