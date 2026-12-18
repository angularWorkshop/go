package main

import "fmt"

func CountFloors(floors []int) map[int]int {
	counts := make(map[int]int)
	for _, floor := range floors {
		counts[floor]++
	}
	return counts
}
func FloorCount(counts map[int]int, floor int) (int, bool) {
	value, ok := counts[floor]
	return value, ok
}
func RemoveFloor(counts map[int]int, floor int) { delete(counts, floor) }

func main() {
	m := CountFloors([]int{2, 1, 2})
	a, ok := FloorCount(m, 2)
	fmt.Println(a, ok)
	fmt.Println(FloorCount(m, 9))
}
