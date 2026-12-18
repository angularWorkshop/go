package main

type Lookup func(string) (string, bool)
type Config struct {
	Port int
	DSN  string
}

func LoadConfig(lookup Lookup) (Config, error) { return Config{}, nil }

func main() {}
