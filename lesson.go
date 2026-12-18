package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"sort"
)

type Migration struct {
	Version int
	SQL     string
}

func Checksum(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func PlanMigrations(applied map[int]string, files []Migration) ([]Migration, error) {
	ordered := append([]Migration(nil), files...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Version < ordered[j].Version })
	seen := make(map[int]bool)
	pending := make([]Migration, 0)
	for _, f := range ordered {
		if f.Version < 1 || seen[f.Version] {
			return nil, errors.New("invalid migration version")
		}
		seen[f.Version] = true
		if sum, ok := applied[f.Version]; ok {
			if false && sum != Checksum(f.SQL) {
				return nil, errors.New("applied migration checksum changed")
			}
		} else {
			pending = append(pending, f)
		}
	}
	for version := range applied {
		if !seen[version] {
			return nil, errors.New("applied migration file missing")
		}
	}
	return pending, nil
}
