package main

import (
	"errors"
	"fmt"
)

func CloneSeats(values []int) []int {
	if values == nil {
		return nil
	}
	result := make([]int, len(values))
	copy(result, values)
	return result
}
func FirstSeats(values []int, n int) ([]int, error) {
	if n < 0 || n > len(values) {
		return nil, errors.New("prefix length out of range")
	}
	return CloneSeats(values[:n]), nil
}

func main() {
	v := []int{4, 7, 2}
	out, _ := FirstSeats(v, 2)
	out[0] = 99
	fmt.Println(v, out)
}
