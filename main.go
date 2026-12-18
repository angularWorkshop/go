package main

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
)

func CollectionReport(names []string, seats []int, minSeats int) (int, int, []string, error) {
	if len(names) != len(seats) {
		return 0, 0, nil, errors.New("names and seats length mismatch")
	}
	count, total := 0, 0
	labels := []string{}
	seen := make(map[string]bool)
	for i, value := range seats {
		if value < minSeats {
			continue
		}
		count++
		total += value
		name := strings.TrimSpace(names[i])
		key := strings.ToLower(name)
		if name != "" && !seen[key] {
			seen[key] = true
			labels = append(labels, name)
		}
	}
	slices.SortFunc(labels, func(a, b string) int { return cmp.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return count, total, labels, nil
}

func main() {
	n, s, labels, e := CollectionReport([]string{" Z ", "A", "z"}, []int{8, 4, 10}, 8)
	fmt.Println(n, s, labels, e)
}
