package main

import (
	"fmt"
	"sort"
)

func main() {
	out := TwoResults(func() int { return 4 }, func() int { return 7 })
	sort.Ints(out)
	fmt.Println(out)
}
