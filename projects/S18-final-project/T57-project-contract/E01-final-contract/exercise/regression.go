package roombook

import "errors"

type CheckResult struct {
	Group, Status string
	Skipped       int
}
type MutantResult struct{ Name, Status string }
type Evidence struct {
	Checks     []CheckResult
	Mutants    []MutantResult
	SourceHash string
}

func RequiredGroups() []string  { return []string{"unit", "http", "race", "postgres", "security"} }
func RequiredMutants() []string { return []string{"overlap", "ownership", "revocation"} }

// The trusted author runner produces observations; this gate never invents them.
func ValidateEvidence(e Evidence) error {
	if len(e.SourceHash) != 64 {
		return errors.New("missing source hash")
	}
	seen := map[string]bool{}
	for _, c := range e.Checks {
		if seen[c.Group] || c.Status != "passed" || c.Skipped != 0 {
			return errors.New("incomplete or skipped check")
		}
		seen[c.Group] = true
	}
	if len(seen) != len(RequiredGroups()) {
		return errors.New("missing group")
	}
	for _, name := range RequiredGroups() {
		if !seen[name] {
			return errors.New("missing required group")
		}
	}
	seen = map[string]bool{}
	for _, m := range e.Mutants {
		if seen[m.Name] || m.Status != "rejected" {
			return errors.New("accepted or incomplete mutant")
		}
		seen[m.Name] = true
	}
	if len(seen) != len(RequiredMutants()) {
		return errors.New("missing mutant")
	}
	for _, name := range RequiredMutants() {
		if !seen[name] {
			return errors.New("missing critical mutant")
		}
	}
	return nil
}
