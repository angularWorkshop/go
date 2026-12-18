package roombook

import "testing"

func TestNormalizeSamples(t *testing.T) {}
func FuzzNormalize(f *testing.F) {
	f.Add(" CEDAR ")
	f.Fuzz(func(t *testing.T, s string) { _ = Normalize(s) })
}
