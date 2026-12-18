package main

func SlowReport(names []string) string {
	out := ""
	for _, name := range names {
		out = copyPrefix(out, name)
	}
	return out
}
func Report(names []string) string { return SlowReport(names) }
func main()                        {}
