package main

import (
	"errors"
	"fmt"
)

func BookingCost(rate int64, hours int) (int64, error) {
	if rate < 0 {
		return 0, errors.New("invalid rate")
	}
	return rate / 100 * int64(hours) * 100, nil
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
