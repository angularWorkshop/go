package main

import (
	"fmt"
	"slices"
)

func FilterSeats(values []int, minSeats int) []int {
	result := []int{}
	for _, value := range values {
		if value >= minSeats {
			result = append(result, value)
		}
	}
	slices.Sort(result)
	return result
}

func main() {
	v := []int{12, 4, 8, 8}
	fmt.Println(FilterSeats(v, 8))
	fmt.Println(v)
}
