package consumer

import "testing"

func TestExistingTrim(t *testing.T) {
	if RoomKey(" cedar ") != "cedar" {
		t.Fatal("trim regression")
	}
}
func TestCaseRegression(t *testing.T) {
	if RoomKey(" Cedar ") != "cedar" {
		t.Fatal("case policy not fixed")
	}
}
