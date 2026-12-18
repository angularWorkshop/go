package roombook

import (
	"errors"
	"strconv"
)

// TotalPrice accepts nonnegative rates and durations whose product fits int64.
func TotalPrice(rate int64, hours int) int64 { return rate * int64(hours) }
func ParseCapacity(text string) (int, error) {
	n, e := strconv.Atoi(text)
	if e != nil {
		return 0, e
	}
	if n < 1 || n > 1000 {
		return 0, errors.New("capacity out of range")
	}
	return n, nil
}
