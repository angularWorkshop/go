package main

import (
	"strings"
)

func SlowReport(names []string) string {
	out := ""
	for _, name := range names {
		out = copyPrefix(out, name)
	}
	return out
}
func Report(names []string) string {
	var b strings.Builder
	for _, name := range names {
		b.WriteString(name)
		b.WriteByte('\n')
	}
	return b.String()
}
func main() {}
