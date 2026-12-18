package main

import "fmt"

func main() {
	venue := "Cedar"
	total := 12
	taken := 4
	available := total - taken
	fmt.Println("Venue:", venue)
	fmt.Println("Rooms:", total)
	fmt.Println("Taken:", taken)
	fmt.Println("Free:", available)
}
