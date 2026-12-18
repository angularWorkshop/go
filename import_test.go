package roombook

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestImportRegressions(t *testing.T) {
	t.Run("bad-json", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "bad.json")
		if e := os.WriteFile(path, []byte("{"), 0600); e != nil {
			t.Fatal(e)
		}
		c := Catalog{[]Room{{ID: 9, Name: "Old", NameKey: "old", Capacity: 4, Equipment: []string{"screen"}}}}
		want := []Room{{ID: 9, Name: "Old", NameKey: "old", Capacity: 4, Equipment: []string{"screen"}}}
		t.Cleanup(func() {
			if !reflect.DeepEqual(c.Rooms, want) {
				t.Error("cleanup got modified state want old snapshot")
			}
		})
		e := c.Import(path)
		if e == nil || !reflect.DeepEqual(c.Rooms, want) {
			t.Fatalf("got %+v error %v want old snapshot and error", c.Rooms, e)
		}
	})
	t.Run("read-error", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing.json")
		c := Catalog{[]Room{{ID: 9, Name: "Old", Capacity: 4}}}
		e := c.Import(path)
		var pe *os.PathError
		if !errors.Is(e, os.ErrNotExist) || !errors.As(e, &pe) || len(c.Rooms) != 1 || c.Rooms[0].ID != 9 {
			t.Fatalf("got %+v error %v want original and path error", c.Rooms, e)
		}
	})
	t.Run("valid-replaces", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "good.json")
		if e := os.WriteFile(path, []byte("[{\"id\":7,\"name\":\"Elm\",\"capacity\":6,\"priceCents\":0}]"), 0600); e != nil {
			t.Fatal(e)
		}
		c := Catalog{[]Room{{ID: 9, Name: "Old", Capacity: 4}}}
		e := c.Import(path)
		if e != nil || len(c.Rooms) != 1 || c.Rooms[0].ID != 7 || c.Rooms[0].NameKey != "elm" {
			t.Fatalf("got %+v error %v want room 7 and normalized name", c.Rooms, e)
		}
	})
}
