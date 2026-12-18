package main

import "fmt"

func main() { fmt.Println(Reports([]func() int{func() int { return 4 }, func() int { return 7 }})) }
