package main

import "fmt"

func main() {
	hours := 4
	var rateKopecks int64 = 1250
	roomName := "Зал"
	var totalKopecks int64
	for hour := 1; hour <= 24; hour++ {
		if hour > hours {
			break
		}
		if hour%3 == 0 {
			continue
		}
		totalKopecks += rateKopecks
	}
	runeCount := 0
	for range roomName {
		runeCount++
	}
	fmt.Println("Total kopecks:", totalKopecks)
	fmt.Println("Runes:", runeCount)
}
