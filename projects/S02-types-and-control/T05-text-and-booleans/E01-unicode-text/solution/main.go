package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	text := "Cedar"
	byteCount := len(text)
	runeCount := utf8.RuneCountInString(text)
	fmt.Printf("Bytes: %d\nRunes: %d\n", byteCount, runeCount)
}
