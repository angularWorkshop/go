package compat

func Count() int {
	n := 0
	for v := range func(yield func(int) bool) { yield(1) } {
		n += v
	}
	return n
}
