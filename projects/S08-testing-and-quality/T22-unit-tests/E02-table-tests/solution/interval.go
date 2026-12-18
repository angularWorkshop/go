package roombook

import (
	"errors"
	"fmt"
	"time"
)

type Interval struct{ Start, End time.Time }

func ParseInterval(start, end string) (Interval, error) {
	s, err := time.Parse(time.RFC3339, start)
	if err != nil {
		return Interval{}, fmt.Errorf("start: %w", err)
	}
	e, err := time.Parse(time.RFC3339, end)
	if err != nil {
		return Interval{}, fmt.Errorf("end: %w", err)
	}
	if !s.Before(e) {
		return Interval{}, errors.New("start must precede end")
	}
	return Interval{s.UTC(), e.UTC()}, nil
}
func Overlaps(a, b Interval) bool {
	return a.Start.Before(a.End) && b.Start.Before(b.End) && a.Start.Before(b.End) && b.Start.Before(a.End)
}
