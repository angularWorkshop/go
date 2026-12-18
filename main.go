package main

import "fmt"

func main() {
	s := NewService(NewMemory())
	r, e := s.Create(Input{" Cedar ", 4, 100})
	fmt.Println(r.Name, r.Capacity, e)
}
