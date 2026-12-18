package main

import (
	"testing"
)

func TestReportBytes(t *testing.T) {
	for _, tc := range []struct {
		names []string
		want  string
	}{{nil, ""}, {[]string{"Cedar"}, "Cedar\n"}, {[]string{"AБ", "", "Elm"}, "AБ\n\nElm\n"}, {[]string{"a\nb", "<&>"}, "a\nb\n<&>\n"}} {
		if got := Report(tc.names); got != tc.want {
			t.Fatalf("report bytes: got %q want %q", got, tc.want)
		}
		if got := SlowReport(tc.names); got != tc.want {
			t.Fatalf("baseline bytes: got %q want %q", got, tc.want)
		}
	}
}
func TestNoPrefixRebuild(t *testing.T) {
	prefixCopies = 0
	names := []string{"Cedar", "Elm", "Birch"}
	_ = SlowReport(names)
	if prefixCopies == 0 {
		t.Fatal("broken diagnostic fixture")
	}
	prefixCopies = 0
	_ = Report(names)
	if prefixCopies != 0 {
		t.Fatal("confirmed copy site still used")
	}
}

var profileSink string

func BenchmarkReport(b *testing.B) {
	names := make([]string, 500)
	for i := range names {
		names[i] = "Cedar meeting room"
	}
	for _, m := range []struct {
		name string
		run  func([]string) string
	}{{"before", SlowReport}, {"after", Report}} {
		b.Run(m.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				profileSink = m.run(names)
			}
		})
	}
}
