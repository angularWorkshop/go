package roombook

import (
	"errors"
	"reflect"
	"testing"
)

func TestDuplicatePreservesRoom(t *testing.T) {
	c := NewCatalog()
	old := Room{ID: 7, Name: "Cedar", NameKey: "cedar", Capacity: 4, Equipment: []string{"screen"}}
	if e := c.Add(old); e != nil {
		t.Fatal(e)
	}
	e := c.Add(Room{ID: 7, Name: "Changed", Capacity: 6})
	got, findErr := c.Find(7)
	if !errors.Is(e, ErrDuplicate) || findErr != nil || !reflect.DeepEqual(got, old) || c.Count() != 1 {
		t.Fatalf("got %+v error %v count %d want old room and duplicate", got, e, c.Count())
	}
}
func TestInvalidDoesNotInsert(t *testing.T) {
	for _, r := range []Room{{ID: 0, Name: "A", Capacity: 4}, {ID: 8, Name: "A", Capacity: 0}, {ID: 8, Name: "A", Capacity: 1001}, {ID: 8, Name: " ", Capacity: 4}, {ID: 8, Name: "A", Capacity: 4, PriceCents: -1}} {
		c := NewCatalog()
		e := c.Add(r)
		if !errors.Is(e, ErrInvalid) || c.Count() != 0 {
			t.Fatalf("got error %v count %d want invalid and zero", e, c.Count())
		}
	}
	c := NewCatalog()
	if e := c.Add(Room{ID: 8, Name: "A", Capacity: 1000}); e != nil {
		t.Fatalf("got %v want accepted maximum", e)
	}
}
func TestMissingHasCause(t *testing.T) {
	c := NewCatalog()
	if _, e := c.Find(99); !errors.Is(e, ErrRoomNotFound) {
		t.Fatalf("got %v want room-not-found cause", e)
	}
}
func TestNormalizedNameAndOwnership(t *testing.T) {
	c := NewCatalog()
	r := Room{ID: 7, Name: " Cedar ", Capacity: 4, Equipment: []string{"screen"}}
	if e := c.Add(r); e != nil {
		t.Fatal(e)
	}
	r.Equipment[0] = "changed"
	got, e := c.Find(7)
	if e != nil || got.Name != "Cedar" || got.NameKey != "cedar" || got.Equipment[0] != "screen" {
		t.Fatalf("got %+v error %v want normalized owned room", got, e)
	}
	got.Equipment[0] = "external"
	again, e := c.Find(7)
	if e != nil || again.Equipment[0] != "screen" {
		t.Fatalf("got %+v error %v want owned screen", again, e)
	}
	if e := c.Add(Room{ID: 8, Name: "CEDAR", Capacity: 4}); !errors.Is(e, ErrDuplicate) || c.Count() != 1 {
		t.Fatalf("got %v count %d want duplicate normalized name", e, c.Count())
	}
}
