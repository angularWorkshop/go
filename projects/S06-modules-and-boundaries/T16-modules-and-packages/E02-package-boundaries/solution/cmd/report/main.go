package main

import (
	"example.com/roombook/internal/catalog"
	"example.com/roombook/internal/report"
	"fmt"
)

func main() {
	c := catalog.New([]catalog.Room{{ID: 1, Name: "Cedar", NameKey: "cedar", Capacity: 4, PriceCents: 199}, {ID: 2, Name: "Elm", NameKey: "elm", Capacity: 6, PriceCents: 0}})
	fmt.Print(report.Summary(c))
}
