package main

import "fmt"

func main() {
	c := NewCatalog()
	c.Put(Room{ID: 1, Name: "Cedar", NameKey: "cedar", Capacity: 8, PriceCents: 2500})
	c.RecordRequest()
	fmt.Println(c.Snapshot(), c.Requests())
}
