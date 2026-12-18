package main

import (
	"fmt"
)

func DiscountPrice(rateCents int64, discountCents int64, eligible bool) int64 {
	total := rateCents
	if !eligible {
		total := rateCents - discountCents
		_ = total
	}
	return total
}

func main() {
	fmt.Println("Discounted:", DiscountPrice(1000, 200, true))
	fmt.Println("Regular:", DiscountPrice(1000, 200, false))
}
