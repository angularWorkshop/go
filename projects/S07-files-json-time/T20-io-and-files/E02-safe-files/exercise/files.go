package roombook

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type CatalogState struct{ Rooms []Room }

func safeName(name string) error {
	if name == "" || name == "." || name == ".." || filepath.IsAbs(name) || filepath.Base(name) != name || strings.ContainsAny(name, "/\\:") {
		return errors.New("plain filename required")
	}
	return nil
}
func rejectLink(root *os.Root, name string) error {
	info, err := root.Lstat(name)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || info.IsDir() {
		return errors.New("regular file required")
	}
	return nil
}
func ImportFile(base, name string, state *CatalogState) error {
	if state == nil {
		return errors.New("missing catalog state")
	}
	if err := safeName(name); err != nil {
		return err
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := rejectLink(root, name); err != nil {
		return err
	}
	f, err := root.Open(name)
	if err != nil {
		return err
	}
	rooms, readErr := ReadCatalog(f, MaxCatalogBytes)
	closeErr := f.Close()
	if readErr != nil {
		state.Rooms = rooms
		return readErr
	}
	if closeErr != nil {
		return closeErr
	}
	state.Rooms = rooms
	return nil
}
func ExportFile(base, name string, rooms []Room) error {
	if err := safeName(name); err != nil {
		return err
	}
	items := make([]json.RawMessage, 0, len(rooms))
	for _, r := range rooms {
		data, e := EncodeRoom(r)
		if e != nil {
			return e
		}
		items = append(items, data)
	}
	data, err := json.Marshal(items)
	if err != nil {
		return err
	}
	if _, err := ReadCatalog(bytes.NewReader(data), MaxCatalogBytes); err != nil {
		return err
	}
	root, err := os.OpenRoot(base)
	if err != nil {
		return err
	}
	defer root.Close()
	if err := rejectLink(root, name); err != nil {
		return err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	temp := fmt.Sprintf(".roombook-%x.tmp", nonce)
	f, err := root.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(temp)
	n, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if n != len(data) {
		return io.ErrShortWrite
	}
	if closeErr != nil {
		return closeErr
	}
	return root.Rename(temp, name)
}
