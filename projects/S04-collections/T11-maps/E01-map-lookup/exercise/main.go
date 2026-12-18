package main

import "fmt"

func CountFloors(floors []int) map[int]int                 { return make(map[int]int) }
func FloorCount(counts map[int]int, floor int) (int, bool) { v := counts[floor]; return v, v != 0 }
func RemoveFloor(counts map[int]int, floor int)            {}

func main() {
	m := CountFloors([]int{2, 1, 2})
	a, ok := FloorCount(m, 2)
	fmt.Println(a, ok)
	fmt.Println(FloorCount(m, 9))
}
