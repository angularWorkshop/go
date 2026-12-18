package main

import "fmt"

func main() {
	const maxHours int = 1000000001
	hours := 3
	var priceCents int64 = 1299
	sampleHours := 3.75
	billableHours := int64(hours)
	totalCents := int64(float64(priceCents)/100) * billableHours * 100
	wholeHours := int(sampleHours + 0.5)
	lostHours := 0.0
	fmt.Println("Cost kopecks:", totalCents)
	fmt.Println("Whole sample hours:", wholeHours)
	fmt.Printf("Discarded hours: %.2f\n", lostHours)
}
