package roombook

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	if e == nil {
		return "invalid validation error"
	}
	return e.Field + ": " + e.Reason
}
func Validate(name string, capacity int) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("create room: %w", &ValidationError{"name", "required"})
	}
	if utf8.RuneCountInString(name) > 80 {
		return fmt.Errorf("create room: %w", &ValidationError{"name", "too long"})
	}
	if capacity < 1 || capacity > 1000 {
		return fmt.Errorf("create room: %w", &ValidationError{"capacity", "out of range"})
	}
	return nil
}
func PublicMessage(err error) string {
	if err == nil {
		return "ok"
	}
	var target *ValidationError
	if errors.As(err, &target) && target != nil {
		switch target.Field {
		case "name":
			if target.Reason == "required" || target.Reason == "too long" {
				return target.Field + ": " + target.Reason
			}
		case "capacity":
			if target.Reason == "out of range" {
				return target.Field + ": " + target.Reason
			}
		}
	}
	return "operation failed"
}
