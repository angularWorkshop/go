package main

import (
	"fmt"
	"strconv"
	"strings"
)

func CheckLanguage(directive string, rangeFunction bool) error {
	parts := strings.Split(directive, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return fmt.Errorf("invalid go directive")
	}
	for _, p := range parts {
		if p == "" {
			return fmt.Errorf("invalid go directive")
		}
		for _, r := range p {
			if r < '0' || r > '9' {
				return fmt.Errorf("invalid go directive")
			}
		}
	}
	major, e1 := strconv.Atoi(parts[0])
	minor, e2 := strconv.Atoi(parts[1])
	if e1 != nil || e2 != nil || major != 1 {
		return fmt.Errorf("invalid go directive")
	}
	if rangeFunction && minor < 23 {
		return fmt.Errorf("range over functions requires Go 1.23 or newer")
	}
	return nil
}
func main() {}
