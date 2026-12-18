package roombook

import "testing"

func TestTotalPrice(t *testing.T) {
	got := TotalPrice(1250, 4)
	want := int64(5000)
	if got != want {
		t.Fatalf("got %d want %d", got, want)
	}
	got = TotalPrice(1250, 0)
	want = 0
	if got != want {
		t.Fatalf("zero hours got %d want %d", got, want)
	}
	got = TotalPrice(0, 4)
	want = 0
	if got != want {
		t.Fatalf("free room got %d want %d", got, want)
	}
	got = TotalPrice(2000000001, 3)
	want = 6000000003
	if got != want {
		t.Fatalf("wide money got %d want %d", got, want)
	}
}
func TestParseCapacity(t *testing.T) {
	got, err := ParseCapacity("1")
	if got != 1 || err != nil {
		t.Fatalf("got %d error %v want 1 no error", got, err)
	}
	got, err = ParseCapacity("1000")
	if got != 1000 || err != nil {
		t.Fatalf("got %d error %v want 1000 no error", got, err)
	}
	got, err = ParseCapacity("0")
	if got != 0 || err == nil {
		t.Fatalf("got %d error %v want 0 and error", got, err)
	}
	got, err = ParseCapacity("1001")
	if got != 0 || err == nil {
		t.Fatalf("got %d error %v want 0 and error", got, err)
	}
	got, err = ParseCapacity("oops")
	if got != 0 || err == nil {
		t.Fatalf("got %d error %v want 0 and error", got, err)
	}
}
