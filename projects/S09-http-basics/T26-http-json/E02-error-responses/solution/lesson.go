package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

func readInput(w http.ResponseWriter, r *http.Request) (Input, int, string) {
	media, params, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if e != nil || media != "application/json" || (params["charset"] != "" && !strings.EqualFold(params["charset"], "utf-8")) {
		return Input{}, 415, "unsupported_media_type"
	}
	r.Body = http.MaxBytesReader(w, r.Body, 65536)
	raw, e := io.ReadAll(r.Body)
	if e != nil {
		var big *http.MaxBytesError
		if errors.As(e, &big) {
			return Input{}, 413, "body_too_large"
		}
		return Input{}, 400, "invalid_json"
	}
	if !utf8.Valid(raw) {
		return Input{}, 400, "invalid_json"
	}
	var in *WireInput
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	if e = d.Decode(&in); e != nil || in == nil || in.Name == nil || in.Capacity == nil || in.PriceCents == nil {
		return Input{}, 400, "invalid_json"
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return Input{}, 400, "invalid_json"
	}
	clean, e := Normalize(Input{*in.Name, *in.Capacity, *in.PriceCents})
	if e != nil {
		return Input{}, 400, "invalid_fields"
	}
	return clean, 0, ""
}
func BoundedCreate(s *Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		in, status, code := readInput(w, r)
		if status != 0 {
			fail(w, status, code)
			return
		}
		created, e := s.Save(0, in)
		if e != nil {
			if errors.Is(e, ErrConflict) {
				fail(w, 409, "conflict")
			} else {
				fail(w, 400, "invalid_fields")
			}
			return
		}
		w.Header().Set("Location", "/api/v1/rooms/"+strconv.FormatInt(created.ID, 10))
		writeJSON(w, 201, created)
	})
}
