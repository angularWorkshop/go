package main

import (
	"strings"
	"sync"
	"testing"
)

func lookup(m map[string]string) Lookup {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}
func TestConfigBoundaries(t *testing.T) {
	t.Parallel()
	dsn := "postgresql://qa:fixture-only@localhost/course"
	for _, port := range []string{"1", "8081", "65535"} {
		c, e := LoadConfig(lookup(map[string]string{"PORT": port, "DATABASE_URL": dsn}))
		if e != nil || c.DSN != dsn || c.Port < 1 {
			t.Fatal(c, e)
		}
	}
	c, e := LoadConfig(lookup(map[string]string{"DATABASE_URL": dsn}))
	if e != nil || c.Port != 8080 {
		t.Fatal(c, e)
	}
	for _, port := range []string{"", "0", "65536", "wrong", " 80", "999999999999999999999999"} {
		c, e = LoadConfig(lookup(map[string]string{"PORT": port, "DATABASE_URL": dsn}))
		if e == nil || c != (Config{}) {
			t.Fatal("invalid port", port, c, e)
		}
	}
}
func TestSafeDSNErrors(t *testing.T) {
	t.Parallel()
	for _, dsn := range []string{"", " ", "mysql://qa:fixture-secret@localhost/course", "postgresql://qa:fixture-secret@/course", "postgresql://qa:fixture-secret@localhost/", "postgresql://qa:fixture-secret@localhost/%zz"} {
		c, e := LoadConfig(lookup(map[string]string{"DATABASE_URL": dsn}))
		if e == nil || c != (Config{}) {
			t.Fatal("invalid DSN accepted")
		}
		if strings.Contains(e.Error(), "fixture-secret") {
			t.Fatal("leaked parser diagnostic")
		}
	}
}
func TestLookupIsolation(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := 0; n < 10; n++ {
				c, e := LoadConfig(lookup(map[string]string{"PORT": "9091", "DATABASE_URL": "postgres://qa:fixture@localhost/lab"}))
				if e != nil || c.Port != 9091 {
					t.Error(c, e)
				}
			}
		}()
	}
	wg.Wait()
}
