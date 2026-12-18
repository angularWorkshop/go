package main

import (
	"fmt"
	"strings"
)

func UniqueNames(values []string) []string {
	result := []string{}
	seen := make(map[string]bool)
	for _, raw := range values {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, name)
	}
	return result
}

func main() {
	fmt.Printf("%q\n", UniqueNames([]string{" Cedar ", "cedar", "СОСНА", " сосна ", ""}))
}
