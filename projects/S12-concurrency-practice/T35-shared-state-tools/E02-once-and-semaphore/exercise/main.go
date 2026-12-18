package main

import (
	"context"
	"fmt"
)

func main() {
	g, e := NewGate(2, func() error { return nil })
	if e != nil {
		panic(e)
	}
	fmt.Println(g.Do(context.Background(), func(context.Context) error { return nil }))
}
