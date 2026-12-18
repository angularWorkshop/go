package main

import (
	"reflect"
	"testing"
)

func TestMembership(t *testing.T) {
	if !Contains([]int{2, 3}, 3) || Contains([]int{2}, 9) || !Contains([]string{"a", "b"}, "b") || Contains([]int(nil), 0) {
		t.Fatal("membership")
	}
	type ID int
	if !Contains([]ID{4}, ID(4)) {
		t.Fatal("named type")
	}
}
func TestStableIndependent(t *testing.T) {
	in := []int{3, 1, 3, 2, 1}
	got := Deduplicate(in)
	if !reflect.DeepEqual(got, []int{3, 1, 2}) || !reflect.DeepEqual(in, []int{3, 1, 3, 2, 1}) {
		t.Fatal(got, in)
	}
	got[0] = 9
	if in[0] != 3 {
		t.Fatal("alias")
	}
	if !reflect.DeepEqual(Deduplicate([]string{"b", "a", "b"}), []string{"b", "a"}) || len(Deduplicate([]int(nil))) != 0 {
		t.Fatal("strings or empty")
	}
}
