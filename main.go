package main

import "fmt"

func main() {
	venue := "Cedar"
	rooms := 8
	available := rooms - 3
	fmt.Printf("Room %s: %d seats\n", venue, rooms)
	fmt.Println("Total rooms: 8")
	fmt.Printf("Free rooms: %d\n", available)
}
