package roombook

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"mime"
	"net/http"
)

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		problem(w, 415, "content_type")
		return false
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil {
		problem(w, 413, "body_limit")
		return false
	}
	// Decode into an object first so null and arrays cannot masquerade as empty commands.
	var object map[string]json.RawMessage
	if json.Unmarshal(data, &object) != nil || object == nil {
		problem(w, 400, "invalid_json")
		return false
	}
	d := json.NewDecoder(bytesReader(data))
	// TODO: reject unknown fields
	if d.Decode(dst) != nil {
		problem(w, 400, "invalid_json")
		return false
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		problem(w, 400, "invalid_json")
		return false
	}
	return true
}
func (a *App) csrf(r *http.Request) bool {
	c, err := r.Cookie("csrf")
	return err == nil && len(c.Value) >= 32 && r.Header.Get("Origin") == a.Origin && subtle.ConstantTimeCompare([]byte(c.Value), []byte(r.Header.Get("X-CSRF-Token"))) == 1
}
func CanRead(p Principal, owner int64) bool { return p.ID > 0 && (p.Role == "admin" || p.ID == owner) }
