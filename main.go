package main

import "fmt"

func main() {
	capacity := 8
	occupied := 3
	status := "available"
	if occupied >= capacity {
		status = "full"
	}
	fmt.Println("Status:", status)
}
