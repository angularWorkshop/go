package main

import "fmt"

func main() {
	capacity := 8
	occupied := 3
	status := "invalid"
	if capacity > 0 && occupied >= 0 && occupied <= capacity {
		switch occupied {
		case capacity:
			status = "full"
		default:
			status = "available"
		}
	}
	fmt.Println("Status:", status)
}
