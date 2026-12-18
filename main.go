package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	rawName := "\t Cedar  Room \n"
	name := rawName
	nameKey := name
	count := utf8.RuneCountInString(name)
	valid := count >= 1 && count <= 80
	invalid := count < 1 || count > 80
	fmt.Printf("Name: %q\nKey: %q\nRunes: %d\nValid: %t\nInvalid: %t\n", name, nameKey, count, valid, invalid)
}
