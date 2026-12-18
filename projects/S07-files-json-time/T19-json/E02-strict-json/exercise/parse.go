package roombook

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

func ParseCreate(text string) (Room, error) {
	trimmed := strings.TrimSpace(text)
	if !utf8.ValidString(text) || len(trimmed) == 0 || trimmed[0] != '{' {
		return Room{}, errors.New("one JSON object required")
	}
	d := json.NewDecoder(strings.NewReader(text))
	var wire wireRoom
	if err := d.Decode(&wire); err != nil {
		return Room{}, err
	}
	var extra json.RawMessage
	if err := d.Decode(&extra); err != io.EOF {
		if err == nil {
			return fromWire(wire)
		}
		return Room{}, err
	}
	return fromWire(wire)
}
