package main

import "fmt"

func BuildSeats(first, second, extra int) []int { return []int{first, second} }
func SumSeats(values []int) int {
	total := 0
	for index := range values {
		total += index
	}
	return total
}

func main() {
	fmt.Println(BuildSeats(4, 7, 2), SumSeats([]int{4, 7, 2}))
}
