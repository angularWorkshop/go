package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestStructuredBoundary(t *testing.T) {
	for _, failed := range []bool{false, true} {
		var b bytes.Buffer
		l := slog.New(slog.NewJSONHandler(&b, nil))
		var err error
		if failed {
			err = errors.New("password=fixture-secret body=fixture-body Authorization=fixture-token")
		}
		LogRequest(l, "req-7", "/api/v1/rooms/{id}", 503, 12*time.Millisecond, err)
		var m map[string]any
		if json.Unmarshal(b.Bytes(), &m) != nil {
			t.Fatal("not JSON")
		}
		want := "INFO"
		if failed {
			want = "ERROR"
		}
		if m["request_id"] != "req-7" || m["route"] != "/api/v1/rooms/{id}" || m["status"] != float64(503) || m["duration_ms"] != float64(12) || m["technical_error"] != failed || m["level"] != want {
			t.Fatal(m)
		}
		if bytes.Count(b.Bytes(), []byte("\n")) != 1 {
			t.Fatal("duplicate event")
		}
		for _, s := range []string{"fixture-secret", "fixture-body", "fixture-token"} {
			if strings.Contains(b.String(), s) {
				t.Fatal("leak")
			}
		}
	}
}
