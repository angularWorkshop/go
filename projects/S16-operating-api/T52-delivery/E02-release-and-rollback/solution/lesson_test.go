package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestReleaseOrdering(t *testing.T) {
	raw, e := os.ReadFile("release-plan.json")
	if e != nil {
		t.Fatal(e)
	}
	var p struct {
		SchemaVersion           int
		Steps                   []string
		ReadinessPath           string
		ExpectedCandidateStatus int
	}
	if e = json.Unmarshal(raw, &p); e != nil {
		t.Fatal(e)
	}
	want := []string{"backup", "restore-check", "expand", "start-candidate", "check-readiness", "rollback", "verify-previous"}
	if p.SchemaVersion != 1 || strings.Join(p.Steps, "|") != strings.Join(want, "|") || p.ReadinessPath != "/readyz" || p.ExpectedCandidateStatus != 503 {
		t.Fatalf("got %+v want restored backup before migration and previous image after failed readiness", p)
	}
}
func TestExpandContract(t *testing.T) {
	raw, e := os.ReadFile("expand.sql")
	if e != nil {
		t.Fatal(e)
	}
	s := strings.ToLower(strings.Join(strings.Fields(string(raw)), " "))
	valid := []string{"alter table rooms add column if not exists delivery_note text not null default '';", "alter table rooms add column delivery_note text not null default '';"}
	for _, v := range valid {
		if s == v {
			return
		}
	}
	t.Fatalf("got %s want additive column preserving old SELECT names and integer money", s)
}
