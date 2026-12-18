package roombook

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

const MaxCatalogBytes int64 = 64 * 1024

func ReadCatalog(r io.Reader, limit int64) ([]Room, error) {
	if limit < 0 || limit > MaxCatalogBytes {
		return nil, errors.New("invalid limit")
	}
	data, readErr := io.ReadAll(io.LimitReader(r, limit+1))
	if readErr != nil {
		return nil, readErr
	}
	if int64(len(data)) > limit {
		return nil, errors.New("catalog too large")
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, errors.New("catalog array required")
	}
	var items []json.RawMessage
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	result := make([]Room, 0, len(items))
	ids := map[int64]bool{}
	names := map[string]bool{}
	for _, item := range items {
		r, err := ParseCreate(string(item))
		if err != nil {
			return nil, err
		}
		if ids[r.ID] || names[r.NameKey] {
			return nil, errors.New("duplicate room ID or name")
		}
		ids[r.ID] = true
		names[r.NameKey] = true
		result = append(result, r)
	}
	return result, nil
}
func WriteReport(w io.Writer, rooms []Room) error {
	text := fmt.Sprintf("Rooms: %d\n", len(rooms))
	n, writeErr := io.WriteString(w, text)
	if writeErr != nil {
		return writeErr
	}
	if n != len(text) {
		return io.ErrShortWrite
	}
	return nil
}

type OpenFunc func(string) (io.ReadCloser, error)

func LoadCatalog(open OpenFunc, name string, limit int64) (rooms []Room, err error) {
	f, err := open(name)
	if err != nil {
		return nil, err
	}
	defer func() {
		closeErr := f.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			rooms = nil
		}
	}()
	return ReadCatalog(f, limit)
}
func LoadFile(path string, limit int64) ([]Room, error) {
	return LoadCatalog(func(name string) (io.ReadCloser, error) { return os.Open(name) }, path, limit)
}
