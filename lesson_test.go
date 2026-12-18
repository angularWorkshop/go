package main

import (
	"reflect"
	"testing"
)

func TestConcreteAPI(t *testing.T) {
	var lookup func([]Room, int64) (Room, bool) = FindRoom
	rooms := []Room{{ID: 1, Name: "Cedar", NameKey: "cedar", Capacity: 8, PriceCents: 1200, Equipment: []string{"screen"}}, {ID: 2, Name: "Elm", NameKey: "elm", Capacity: 4, PriceCents: 0, Equipment: []string{}}, {ID: 1, Name: "Other", NameKey: "other", Capacity: 3, PriceCents: 900}}
	got, ok := lookup(rooms, 1)
	if !ok || !reflect.DeepEqual(got, rooms[0]) {
		t.Fatal("first match/all fields", got, ok)
	}
	if got, ok := lookup(rooms, 9); ok || !reflect.DeepEqual(got, Room{}) {
		t.Fatal("missing", got, ok)
	}
	if !reflect.DeepEqual(RoomIDs(rooms), []int64{1, 2}) {
		t.Fatal("stable IDs")
	}
	if _, ok := lookup(nil, 1); ok {
		t.Fatal("empty")
	}
	if len(RoomIDs(nil)) != 0 {
		t.Fatal("empty IDs")
	}
}
func TestLookupOwnership(t *testing.T) {
	rooms := []Room{{ID: 1, Name: "Cedar", NameKey: "cedar", Capacity: 8, PriceCents: 10000000, Equipment: []string{"screen", "board"}}}
	got, ok := FindRoom(rooms, 1)
	if !ok {
		t.Fatal("missing")
	}
	got.Equipment[0] = "changed"
	if rooms[0].Equipment[0] != "screen" {
		t.Fatal("result aliases source equipment")
	}
	rooms[0].Equipment[1] = "source edit"
	if got.Equipment[1] != "board" {
		t.Fatal("source aliases result equipment")
	}
	ids := RoomIDs(rooms)
	ids[0] = 99
	if rooms[0].ID != 1 {
		t.Fatal("IDs mutate input")
	}
	for _, equipment := range [][]string{nil, {}} {
		rooms[0].Equipment = equipment
		got, _ := FindRoom(rooms, 1)
		if !reflect.DeepEqual(got, rooms[0]) {
			t.Fatal("nil/empty changed", got)
		}
	}
}
