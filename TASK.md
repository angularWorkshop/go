# When two slices share data

The starter returns the same slice instead of a clone, so changing the result also changes the source data.

A clone and a prefix live in their own storage, and nil stays nil.

Изменяй только main.go. Публичное соглашение: CloneSeats(values []int) []int; FirstSeats(values []int, n int) ([]int, error).
Edit only main.go. Public agreement: CloneSeats(values []int) []int; FirstSeats(values []int, n int) ([]int, error).

```text
[4 7 2] [99 7]
```
