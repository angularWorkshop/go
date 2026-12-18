package main

import "fmt"

func main() {
	total := 12
	taken := 4
	available := total - taken
	taken = 7
	fmt.Println("Rooms:", total)
	fmt.Println("Taken:", taken)
	fmt.Println("Free:", available)
}
