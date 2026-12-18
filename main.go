package main

import (
	"fmt"
)

func TotalPrice(rateCents int64, hours int) int64 { return rateCents * int64(hours) }

func main() {
	fmt.Println("Cost kopecks:", TotalPrice(1299, 3))
}
