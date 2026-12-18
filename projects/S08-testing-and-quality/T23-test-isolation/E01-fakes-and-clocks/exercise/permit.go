package roombook

import (
	"fmt"
	"time"
)

type Permit struct{ ExpiresAt time.Time }
type Repository interface{ Load(string) (Permit, error) }

func Allowed(repo Repository, clock func() time.Time, id string) (bool, error) {
	p, e := repo.Load(id)
	if e != nil {
		return false, fmt.Errorf("load permit: %w", e)
	}
	return clock().Before(p.ExpiresAt), nil
}
