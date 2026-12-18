package main

import "fmt"

func main() {
	venue := "Cedar"
	rooms := 8
	available := rooms - 3
	roomLine := fmt.Sprintf("Room %s: %d seats", venue, rooms)
	fmt.Println(roomLine)
	fmt.Printf("Total rooms: %d\n", rooms)
	fmt.Printf("Free rooms: %d\n", available)
}
