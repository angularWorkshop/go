package main

import "fmt"

func main() {
	hours := 4
	var rateKopecks int64 = 1250
	roomName := "Зал"
	var totalKopecks int64 = int64(hours) * rateKopecks
	runeCount := len(roomName)
	fmt.Println("Total kopecks:", totalKopecks)
	fmt.Println("Runes:", runeCount)
}
