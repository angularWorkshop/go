package main

import (
	"fmt"
	"sync"
)

func main() {
	c := &Counter{}
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); c.Add(1) }()
	}
	wg.Wait()
	fmt.Println(c.Value())
}
