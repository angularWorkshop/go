package main

type Config struct {
	Port                         int
	DSN, AccessKey, RefreshToken string
}

func SafeReport(c Config) string { return c.DSN + c.AccessKey + c.RefreshToken }
func IncidentAction() string     { return "delete the line" }

func main() {}
