package main

import (
	"fmt"
)

func PriceFor(code string) (int64, bool) { return 0, false }

func main() {
	p, ok := PriceFor("CEDAR")
	fmt.Println("CEDAR:", p, ok)
	p, ok = PriceFor("ELM")
	fmt.Println("ELM:", p, ok)
	p, ok = PriceFor("UNKNOWN")
	fmt.Println("UNKNOWN:", p, ok)
}
