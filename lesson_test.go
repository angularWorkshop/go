package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"testing"
)

func TestJSONContract(t *testing.T) {
	for _, rooms := range [][]Room{nil, {}, {{ID: 1, Name: "Cedar", NameKey: "secret", Capacity: 8, PriceCents: 1200, Equipment: []string{"screen"}}}, {{ID: 2, Name: "A\"Б\\", NameKey: "internal", Capacity: 1000, PriceCents: 10000000}, {ID: 1, Name: "<Elm>", NameKey: "elm", Capacity: 1, PriceCents: 0}}} {
		for _, fn := range []func([]Room) ([]byte, error){EncodeRooms, EncodeRoomsStream} {
			before := slices.Clone(rooms)
			for i := range before {
				before[i].Equipment = slices.Clone(rooms[i].Equipment)
			}
			data, err := fn(rooms)
			if err != nil {
				t.Fatal(err)
			}
			var got []map[string]json.RawMessage
			if json.Unmarshal(data, &got) != nil || got == nil || len(got) != len(rooms) {
				t.Fatal("array/count", string(data))
			}
			for i, r := range rooms {
				if len(got[i]) != 4 {
					t.Fatal("only four public fields", string(data))
				}
				want := map[string]any{"id": r.ID, "name": r.Name, "capacity": r.Capacity, "priceCents": r.PriceCents}
				for key, value := range want {
					expected, _ := json.Marshal(value)
					var actualValue, expectedValue any
					if json.Unmarshal(got[i][key], &actualValue) != nil || json.Unmarshal(expected, &expectedValue) != nil || !reflect.DeepEqual(actualValue, expectedValue) {
						t.Fatal("key/value/order", key, string(data))
					}
				}
			}
			if !reflect.DeepEqual(rooms, before) {
				t.Fatal("input mutated, including nested/internal fields")
			}
		}
	}
}

var benchmarkSink []byte

func BenchmarkEncodeRooms(b *testing.B) {
	for _, size := range []int{0, 10, 1000} {
		rooms := make([]Room, size)
		for i := range rooms {
			rooms[i] = Room{ID: int64(i + 1), Name: "Cedar", NameKey: "cedar", Capacity: 8, PriceCents: 1200, Equipment: []string{"screen"}}
		}
		for _, m := range []struct {
			name string
			run  func([]Room) ([]byte, error)
		}{{"marshal", EncodeRooms}, {"encoder", EncodeRoomsStream}} {
			b.Run(fmt.Sprintf("%s/%d", m.name, size), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					out, err := m.run(rooms)
					if err != nil {
						b.Fatal(err)
					}
					benchmarkSink = out
				}
			})
		}
	}
}
