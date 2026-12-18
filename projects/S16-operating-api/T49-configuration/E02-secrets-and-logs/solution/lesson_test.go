package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestSecretRedaction(t *testing.T) {
	for _, port := range []int{1, 8080, 65535} {
		out := SafeReport(Config{port, "postgresql://qa:fixture-password@localhost/lab", "fixture-access-key", "fixture-refresh-token"})
		for _, s := range []string{"fixture-password", "fixture-access-key", "fixture-refresh-token"} {
			if strings.Contains(out, s) {
				t.Fatal("secret leaked")
			}
		}
		var m map[string]any
		if json.Unmarshal([]byte(out), &m) != nil || m["port"] != float64(port) || len(m) != 4 {
			t.Fatal("report contract", m)
		}
		for _, k := range []string{"database", "accessKey", "refreshToken"} {
			if m[k] != "[REDACTED]" {
				t.Fatal(k, m)
			}
		}
	}
}
func TestRotationAndExample(t *testing.T) {
	action := IncidentAction()
	if !strings.Contains(action, "revoke") || !strings.Contains(action, "rotate") {
		t.Fatal("revocation and rotation required")
	}
	b, e := os.ReadFile(".env.example")
	if e != nil {
		t.Fatal(e)
	}
	entries := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			t.Fatal(line)
		}
		entries[k] = v
	}
	for _, k := range []string{"DATABASE_URL", "ACCESS_KEY", "REFRESH_TOKEN"} {
		if entries[k] != "CHANGE_ME_NOT_A_CREDENTIAL" {
			t.Fatal("example must be unusable", k)
		}
	}
}
