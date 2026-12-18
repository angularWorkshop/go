package main

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestFieldsAndOwnedSnapshot(t *testing.T) {
	c := NewCatalog()
	r := Room{ID: 1, Name: "Cedar", NameKey: "cedar", Capacity: 8, PriceCents: 2500, Equipment: []string{"screen"}}
	c.Put(r)
	r.Equipment[0] = "outside"
	a := c.Snapshot()
	if len(a) != 1 || a[0].Equipment[0] != "screen" || a[0].PriceCents != 2500 || a[0].NameKey != "cedar" {
		t.Fatal(a)
	}
	a[0].Name = "changed"
	a[0].Equipment[0] = "changed"
	if c.Snapshot()[0].Name != "Cedar" || c.Snapshot()[0].Equipment[0] != "screen" {
		t.Fatal("aliased snapshot")
	}
	r.Name = "Elm"
	r.NameKey = "elm"
	r.Capacity = 4
	c.Put(r)
	if c.Snapshot()[0].Capacity != 4 {
		t.Fatal("update lost")
	}
}
func TestSortedSnapshot(t *testing.T) {
	c := NewCatalog()
	for _, id := range []int64{3, 1, 2} {
		c.Put(Room{ID: id, Name: fmt.Sprint(id)})
	}
	a := c.Snapshot()
	if !reflect.DeepEqual([]int64{a[0].ID, a[1].ID, a[2].ID}, []int64{1, 2, 3}) {
		t.Fatal(a)
	}
}
func TestConcurrentReadWrite(t *testing.T) {
	c := NewCatalog()
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 1; i <= 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			<-start
			for n := 0; n < 100; n++ {
				c.Put(Room{ID: int64(id), Name: fmt.Sprint(id), Capacity: 8, PriceCents: 2500, Equipment: []string{"screen"}})
				for _, r := range c.Snapshot() {
					if r.Capacity != 8 || r.PriceCents != 2500 || len(r.Equipment) != 1 || r.Equipment[0] != "screen" {
						t.Error("torn fields")
					}
					r.Equipment[0] = "outside"
				}
				c.RecordRequest()
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if c.Requests() != 800 || len(c.Snapshot()) != 8 {
		t.Fatal(c.Requests(), c.Snapshot())
	}
}
func TestEmptyAndIndependentCounters(t *testing.T) {
	a, b := NewCatalog(), NewCatalog()
	if a.Snapshot() == nil {
		t.Fatal("nil list")
	}
	a.RecordRequest()
	a.RecordRequest()
	if a.Requests() != 2 || b.Requests() != 0 {
		t.Fatal("counter ownership")
	}
}
