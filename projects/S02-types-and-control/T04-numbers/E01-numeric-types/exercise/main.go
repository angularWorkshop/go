package main

import "fmt"

func main() {
	var hours int64 = 3
	var priceCents int64 = 1299
	seats := 17
	groupSize := 6
	totalCents := priceCents + hours
	groups := seats / groupSize
	remaining := seats / groupSize
	fmt.Println("Cost kopecks:", totalCents)
	fmt.Println("Full groups:", groups)
	fmt.Println("Remaining seats:", remaining)
}
