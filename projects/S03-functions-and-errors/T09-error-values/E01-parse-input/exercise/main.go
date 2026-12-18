package main

import (
	"fmt"
	"strconv"
)

func ParseCapacity(raw string) (int, error) { value, _ := strconv.Atoi(raw); return value, nil }

func main() {
	value, err := ParseCapacity("24")
	if err != nil {
		fmt.Println("Invalid:", true)
		return
	}
	fmt.Println("Capacity:", value)
	_, err = ParseCapacity("desk")
	fmt.Println("Invalid:", err != nil)
}
