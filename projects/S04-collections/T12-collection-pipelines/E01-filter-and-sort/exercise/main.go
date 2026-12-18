package main

import (
	"fmt"
	"slices"
)

func FilterSeats(values []int, minSeats int) []int { _ = slices.Sort[[]int]; return values }

func main() {
	v := []int{12, 4, 8, 8}
	fmt.Println(FilterSeats(v, 8))
	fmt.Println(v)
}
