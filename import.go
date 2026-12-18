package roombook

import (
	"fmt"
	"os"
)

type Catalog struct{ Rooms []Room }

// Import accepts only caller-owned exercise paths; public path confinement is separate.
func (c *Catalog) Import(path string) error {
	f, e := os.Open(path)
	if e != nil {
		return fmt.Errorf("open catalog: %w", e)
	}
	next, readErr := ReadCatalog(f, MaxCatalogBytes)
	closeErr := f.Close()
	if readErr != nil {
		return fmt.Errorf("read catalog: %w", readErr)
	}
	if closeErr != nil {
		return closeErr
	}
	c.Rooms = next
	return nil
}
