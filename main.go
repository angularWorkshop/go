package main

import "fmt"

func BuildSeats(first, second, extra int) []int {
	values := []int{first, second}
	values = append(values, extra)
	return values
}

func SumSeats(values []int) int {
	total := 0
	for _, value := range values {
		total += value
	}
	return total
}

func main() {
	fmt.Println(BuildSeats(4, 7, 2), SumSeats([]int{4, 7, 2}))
}
