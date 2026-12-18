package main

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type Lookup func(string) (string, bool)
type Config struct {
	Port int
	DSN  string
}

func LoadConfig(lookup Lookup) (Config, error) {
	p, ok := lookup("PORT")
	if !ok {
		p = "8080"
	}
	port, err := strconv.Atoi(p)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("invalid PORT")
	}
	dsn, ok := lookup("DATABASE_URL")
	u, e := url.Parse(dsn)
	if !ok || strings.TrimSpace(dsn) == "" || e != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" || u.Path == "" || u.Path == "/" {
		return Config{}, fmt.Errorf("invalid DATABASE_URL")
	}
	return Config{port, dsn}, nil
}

func main() {}
