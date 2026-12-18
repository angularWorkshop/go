package roombook

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNormalizeSamples(t *testing.T) {
	if got := Normalize(" CEDAR "); got != "cedar" {
		t.Fatalf("got %q want cedar", got)
	}
	if got := FormatCapacity(4); got != "Capacity: 4" {
		t.Fatalf("got %q want Capacity: 4", got)
	}
}
func FuzzNormalize(f *testing.F) {
	for _, seed := range []string{"", " CEDAR ", " ЗАЛ ", "e\u0301", "ω"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !utf8.ValidString(s) {
			return
		}
		got := Normalize(s)
		again := Normalize(got)
		if again != got {
			t.Fatalf("idempotence got %q want %q", again, got)
		}
		if got != strings.TrimSpace(got) || got != strings.ToLower(got) {
			t.Fatalf("normalization got %q want trimmed lowercase", got)
		}
	})
}
