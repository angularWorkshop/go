package main

import "fmt"

func main() {
	total := 12
	taken := 4
	taken = 7
	// available считался до строки taken = 7: свободные комнаты считались от устаревшего taken.
	available := total - taken
	fmt.Println("Rooms:", total)
	fmt.Println("Taken:", taken)
	fmt.Println("Free:", available)
}
