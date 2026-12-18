package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
)

func Create(s *Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		media, params, e := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if e != nil || media != "application/json" || (params["charset"] != "" && !strings.EqualFold(params["charset"], "utf-8")) {
			fail(w, 415, "unsupported_media_type")
			return
		}
		var in *WireInput
		d := json.NewDecoder(r.Body)
		d.DisallowUnknownFields()
		if d.Decode(&in) != nil || in == nil || in.Name == nil || in.Capacity == nil || in.PriceCents == nil {
			fail(w, 400, "invalid_json")
			return
		}
		var extra any
		if d.Decode(&extra) != io.EOF {
			fail(w, 400, "invalid_json")
			return
		}
		created, e := s.Save(0, Input{*in.Name, *in.Capacity, *in.PriceCents})
		if e != nil {
			status := 400
			if errors.Is(e, ErrConflict) {
				status = 409
			}
			fail(w, status, "invalid_fields")
			return
		}
		w.Header().Set("Location", "/api/v1/rooms/"+strconv.FormatInt(created.ID, 10))
		writeJSON(w, 201, created)
	})
}
