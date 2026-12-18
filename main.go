package main

import "fmt"

func main() {
	text := "Cedar"
	byteCount := len(text)
	runeCount := len(text)
	fmt.Printf("Bytes: %d\nRunes: %d\n", byteCount, runeCount)
}
