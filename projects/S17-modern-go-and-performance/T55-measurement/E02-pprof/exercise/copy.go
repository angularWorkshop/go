package main

var prefixCopies int

//go:noinline
func copyPrefix(prefix, name string) string { prefixCopies++; return prefix + name + "\n" }
