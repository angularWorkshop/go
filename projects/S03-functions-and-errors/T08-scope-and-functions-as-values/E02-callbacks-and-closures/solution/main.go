package main

import (
	"fmt"
)

func ApplyPrice(rate int64, transform func(int64) int64) int64 { return transform(rate) }
func DoublePrice(rate int64) int64                             { return rate * 2 }
func WithDiscount(discount int64) func(int64) int64 {
	return func(rate int64) int64 { return rate - discount }
}

func main() {
	fmt.Println("Double:", ApplyPrice(1000, DoublePrice))
	fmt.Println("Discount:", ApplyPrice(1000, WithDiscount(200)))
}
