package main

import "fmt"

func main() {
	const maxHours int = 1000000001
	hours := 3
	var priceCents int64 = 1299
	sampleHours := 3.75
	billableHours := int64(hours)
	totalCents := priceCents * billableHours
	wholeHours := int(sampleHours)
	lostHours := sampleHours - float64(wholeHours)
	fmt.Println("Cost kopecks:", totalCents)
	fmt.Println("Whole sample hours:", wholeHours)
	fmt.Printf("Discarded hours: %.2f\n", lostHours)
}
