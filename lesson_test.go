package main

import (
	"reflect"
	"testing"
)

func TestSnapshotAndEarlyStop(t *testing.T) {
	first := Room{ID: 1, Name: "Cedar", NameKey: "cedar", Capacity: 8, PriceCents: 1200, Equipment: []string{"screen"}}
	second := Room{ID: 2, Name: "Elm", NameKey: "elm", Capacity: 4, PriceCents: 0}
	src := map[int64]Room{2: second, 1: first}
	seq := RoomsSnapshot(src)
	src[1] = Room{ID: 1, Name: "Changed", NameKey: "changed", Capacity: 12, PriceCents: 2400}
	delete(src, 2)
	src[3] = Room{ID: 3, Name: "Birch", NameKey: "birch", Capacity: 3, PriceCents: 500}
	visits := 0
	seq(func(r Room) bool {
		visits++
		if !reflect.DeepEqual(r, first) {
			t.Fatal("first/all fields", r)
		}
		return false
	})
	if visits != 1 {
		t.Fatal("yield ignored false", visits)
	}
	if got := collect(seq); !reflect.DeepEqual(got, []Room{first, second}) {
		t.Fatal("creation snapshot/order", got)
	}
}
func TestNestedOwnership(t *testing.T) {
	src := map[int64]Room{1: {ID: 1, Name: "Cedar", NameKey: "cedar", Capacity: 8, PriceCents: 999, Equipment: []string{"screen", "board"}}}
	seq := RoomsSnapshot(src)
	src[1].Equipment[0] = "source edit"
	got := collect(seq)
	if got[0].Equipment[0] != "screen" {
		t.Fatal("shallow creation snapshot")
	}
	got[0].Equipment[1] = "consumer edit"
	if src[1].Equipment[1] != "board" {
		t.Fatal("yield aliases map")
	}
	again := collect(seq)
	if again[0].Equipment[1] != "board" {
		t.Fatal("yield aliases reusable snapshot")
	}
	seq(func(r Room) bool { r.Equipment[0] = "early edit"; return false })
	if collect(seq)[0].Equipment[0] != "screen" {
		t.Fatal("early consumer mutated snapshot")
	}
	for _, equipment := range [][]string{nil, {}} {
		r := src[1]
		r.Equipment = equipment
		got := collect(RoomsSnapshot(map[int64]Room{1: r}))
		if !reflect.DeepEqual(got, []Room{r}) {
			t.Fatal("nil/empty", got)
		}
	}
}
func TestRangeBreak(t *testing.T) {
	src := map[int64]Room{3: {ID: 3, Name: "Birch", NameKey: "birch", Capacity: 3, PriceCents: 500}, 1: {ID: 1, Name: "Cedar", NameKey: "cedar", Capacity: 8, PriceCents: 1200}, 2: {ID: 2, Name: "Elm", NameKey: "elm", Capacity: 4, PriceCents: 0}}
	seq := RoomsSnapshot(src)
	n := 0
	for r := range seq {
		n++
		if r.ID != 1 {
			t.Fatal("order")
		}
		break
	}
	if n != 1 {
		t.Fatal(n)
	}
	want := []Room{src[1], src[2], src[3]}
	if got := collect(seq); !reflect.DeepEqual(got, want) {
		t.Fatal("slice equivalence", got)
	}
	if len(collect(RoomsSnapshot(nil))) != 0 {
		t.Fatal("empty")
	}
}
func collect(seq func(func(Room) bool)) []Room {
	out := []Room{}
	seq(func(r Room) bool { out = append(out, r); return true })
	return out
}
