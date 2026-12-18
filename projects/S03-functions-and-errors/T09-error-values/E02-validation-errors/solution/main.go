package main

import (
	"errors"
	"fmt"
)

func BookingCost(rate int64, hours int) (int64, error) {
	if rate < 0 {
		return 0, errors.New("rate must be nonnegative")
	}
	if hours <= 0 {
		return 0, fmt.Errorf("hours must be positive: %d", hours)
	}
	return rate * int64(hours), nil
}

func main() {
	value, err := BookingCost(1299, 3)
	if err != nil {
		fmt.Println("Invalid:", true)
		return
	}
	fmt.Println("Cost kopecks:", value)
	_, err = BookingCost(1299, 0)
	fmt.Println("Invalid:", err != nil)
}
