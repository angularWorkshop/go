package main

import (
	"encoding/base64"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestPinnedDependency(t *testing.T) {
	proxy := filepath.Join(t.TempDir(), "proxy")
	err := filepath.WalkDir("proxy", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, e := filepath.Rel("proxy", path)
		if e != nil {
			return e
		}
		target := filepath.Join(proxy, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		if strings.HasSuffix(target, ".b64") {
			target = strings.TrimSuffix(target, ".b64")
			data, e = base64.StdEncoding.DecodeString(strings.TrimSpace(string(data)))
			if e != nil {
				return e
			}
		}
		return os.WriteFile(target, data, 0644)
	})
	if err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	env := append(os.Environ(), "GOFLAGS=-modcacherw", "GOTOOLCHAIN=local", "GOWORK=off", "GOPROXY=file://"+filepath.ToSlash(proxy), "GOSUMDB=off", "GOMODCACHE="+filepath.Join(cache, "mod"))
	for _, args := range [][]string{{"list", "-m", "-json", "example.com/roomlabel"}, {"mod", "download", "-json", "example.com/roomlabel@v1.2.4"}, {"test", "-mod=readonly", "-v", "-count=1", "./..."}} {
		cmd := exec.Command("go", args...)
		cmd.Dir = "dependency"
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		t.Logf("go %v\n%s", args, out)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		if args[0] == "list" {
			var selected struct {
				Path    string
				Version string
				Replace *json.RawMessage
			}
			if json.Unmarshal(out, &selected) != nil || selected.Path != "example.com/roomlabel" || selected.Version != "v1.2.4" || selected.Replace != nil {
				t.Fatal("actual selected module", string(out))
			}
		}
		if args[0] == "mod" {
			var got struct{ Sum string }
			if json.Unmarshal(out, &got) != nil || got.Sum != "h1:nlslND+JBEVIHDWt9eRr5wUs0GypzCM2KO/cX/3t+Gw=" {
				t.Fatal("actual downloaded checksum", string(out))
			}
		}
	}
}
func TestDatedOfflineReport(t *testing.T) {
	data, err := os.ReadFile("review.json")
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		ReportDate string
		LiveLookup bool
		Reachable  bool
	}
	if json.Unmarshal(data, &r) != nil || r.ReportDate != "2026-12-08" || r.LiveLookup || !r.Reachable {
		t.Fatal("date, reachability or invented live lookup")
	}
}
