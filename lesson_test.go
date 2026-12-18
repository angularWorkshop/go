package main

import (
	"os"
	"strings"
	"testing"
)

func TestFeatureMinimum(t *testing.T) {
	if CheckLanguage("1.22", true) == nil {
		t.Fatal("false compatibility")
	}
	if CheckLanguage("1.23", true) != nil {
		t.Fatal("minimum")
	}
	if CheckLanguage("1.22", false) != nil {
		t.Fatal("ordinary loop")
	}
	if CheckLanguage("not-a-version", true) == nil {
		t.Fatal("malformed")
	}
}
func TestDirectiveForms(t *testing.T) {
	for _, s := range []string{"1.23.0", "1.27.4"} {
		if CheckLanguage(s, true) != nil {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"1", "1.23.x", "1.23.0.1", "1.-1", "2.23", "1.23beta1"} {
		if CheckLanguage(s, true) == nil {
			t.Fatal(s)
		}
	}
	data, err := os.ReadFile("compat/go.mod")
	if err != nil || !strings.Contains(string(data), "go 1.23.0") {
		t.Fatal("correct the supplied module directive", err)
	}
}
