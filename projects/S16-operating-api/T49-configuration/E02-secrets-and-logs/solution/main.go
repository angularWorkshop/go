package main

import (
	"encoding/json"
)

type Config struct {
	Port                         int
	DSN, AccessKey, RefreshToken string
}

func SafeReport(c Config) string {
	b, _ := json.Marshal(map[string]any{"port": c.Port, "database": "[REDACTED]", "accessKey": "[REDACTED]", "refreshToken": "[REDACTED]"})
	return string(b)
}
func IncidentAction() string {
	return "revoke-and-rotate; removing a Git line does not revoke the disclosed value"
}

func main() {}
