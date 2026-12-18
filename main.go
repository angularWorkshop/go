package main

import (
	"fmt"
	"strings"
)

func UniqueNames(values []string) []string { _ = strings.TrimSpace; return values }

func main() {
	fmt.Printf("%q\n", UniqueNames([]string{" Cedar ", "cedar", "СОСНА", " сосна ", ""}))
}
