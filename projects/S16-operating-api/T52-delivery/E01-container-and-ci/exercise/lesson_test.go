package main

import (
	"os"
	"strings"
	"testing"
)

func TestImageBoundary(t *testing.T) {
	raw, e := os.ReadFile("Dockerfile")
	if e != nil {
		t.Fatal(e)
	}
	d := string(raw)
	lines := []string{}
	for _, l := range strings.Split(d, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "#") {
			lines = append(lines, l)
		}
	}
	if len(lines) != 10 {
		t.Fatalf("got %d instructions want 10 in this constrained recipe", len(lines))
	}
	expected := []string{"FROM golang:1.27.4-bookworm@sha256:ce59b41415e2524ae99926fe1f37ce48ba8c194dcbd2a56a65436cdcefa2bd34 AS build", "WORKDIR /src", "COPY go.mod go.sum main.go version.go ./", "COPY vendor/ ./vendor/", "RUN CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off go build -mod=vendor -trimpath -o /app .", "FROM scratch", "COPY --from=build /app /app", "USER 10001:10001", "EXPOSE 8080", "ENTRYPOINT [\"/app\"]"}
	for i, l := range lines {
		if i == 7 {
			if l != "USER 10001:10001" && l != "USER 65532:65532" {
				t.Fatalf("got %s want numeric non-root runtime user", l)
			}
			continue
		}
		if l != expected[i] {
			t.Fatalf("instruction %d got %q want %q", i, l, expected[i])
		}
	}
	raw, e = os.ReadFile(".dockerignore")
	if e != nil {
		t.Fatal(e)
	}
	if strings.TrimSpace(string(raw)) != strings.TrimSpace("*\n!go.mod\n!go.sum\n!main.go\n!version.go\n!vendor/\n!vendor/**\n") {
		t.Fatal("got broad context want explicit source and vendor allowlist")
	}
}
func TestCIFailClosed(t *testing.T) {
	raw, e := os.ReadFile("ci.sh")
	if e != nil {
		t.Fatal(e)
	}
	active := []string{}
	for _, l := range strings.Split(string(raw), "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "#") {
			active = append(active, l)
		}
	}
	want := []string{"set -eu", "go build ./...", "go vet ./...", "go test -count=1 ./...", "go test -race -count=1 ./...", "go test -tags=integration -count=1 ./..."}
	if strings.Join(active, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got %v want fail-fast five executable stages", active)
	}
}
