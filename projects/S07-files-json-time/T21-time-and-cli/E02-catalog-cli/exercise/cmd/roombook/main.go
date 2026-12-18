package main

import (
	"example.com/roombook"
	"os"
)

func main() { os.Exit(roombook.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
