package roombook

import (
	"testing"
	"time"
)

func TestOverlaps(t *testing.T) {
	point := func(hour, minute int) time.Time { return time.Date(2026, 12, 1, hour, minute, 0, 0, time.UTC) }
	a := Interval{point(9, 0), point(10, 0)}
	cases := []struct {
		name string
		b    Interval
		want bool
	}{
		{"adjacent", Interval{point(10, 0), point(11, 0)}, false},
		{"contained", Interval{point(9, 15), point(9, 45)}, true},
		{"identical", Interval{point(9, 0), point(10, 0)}, true},
		{"separated", Interval{point(11, 0), point(12, 0)}, false},
		{"partial", Interval{point(9, 30), point(10, 30)}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Overlaps(a, c.b)
			if got != c.want {
				t.Errorf("forward got %t want %t", got, c.want)
			}
			got = Overlaps(c.b, a)
			if got != c.want {
				t.Errorf("reverse got %t want %t", got, c.want)
			}
		})
	}
}
