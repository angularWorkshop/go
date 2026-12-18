package main

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

func CollectionReport(names []string, seats []int, minSeats int) (int, int, []string, error) {
	_ = cmp.Compare[string]
	_ = errors.New
	_ = slices.Sort[[]string]
	_ = strings.TrimSpace
	return len(names), 0, names, nil
}

func main() {
	n, s, labels, e := CollectionReport([]string{" Z ", "A", "z"}, []int{8, 4, 10}, 8)
	fmt.Println(n, s, labels, e)
}
