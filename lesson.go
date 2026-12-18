package main

import (
	"errors"
	"net/http"
	"strconv"
)

func CRUD(s *Store) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /api/v1/rooms", List(s))
	idOf := func(w http.ResponseWriter, r *http.Request) (int64, bool) {
		id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if e != nil || id <= 0 {
			fail(w, 400, "invalid_id")
			return 0, false
		}
		return id, true
	}
	mux.HandleFunc("GET /api/v1/rooms/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := idOf(w, r)
		if !ok {
			return
		}
		room, ok := s.Find(id)
		if !ok {
			fail(w, 404, "not_found")
			return
		}
		writeJSON(w, 200, room)
	})
	save := func(replace bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id := int64(0)
			if replace {
				var ok bool
				id, ok = idOf(w, r)
				if !ok {
					return
				}
			}
			in, status, code := readInput(w, r)
			if status != 0 {
				fail(w, status, code)
				return
			}
			room, e := s.Save(id, in)
			if e != nil {
				status = 400
				code = "invalid_fields"
				if errors.Is(e, ErrConflict) {
					status = 400
					code = "conflict"
				}
				if errors.Is(e, ErrMissing) {
					status = 404
					code = "not_found"
				}
				fail(w, status, code)
				return
			}
			status = 200
			if !replace {
				status = 201
				w.Header().Set("Location", "/api/v1/rooms/"+strconv.FormatInt(room.ID, 10))
			}
			writeJSON(w, status, room)
		}
	}
	mux.HandleFunc("POST /api/v1/rooms", save(false))
	mux.HandleFunc("PUT /api/v1/rooms/{id}", save(true))
	mux.HandleFunc("DELETE /api/v1/rooms/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := idOf(w, r)
		if !ok {
			return
		}
		if !s.Delete(id) {
			fail(w, 404, "not_found")
			return
		}
		w.WriteHeader(204)
	})
	return mux
}
