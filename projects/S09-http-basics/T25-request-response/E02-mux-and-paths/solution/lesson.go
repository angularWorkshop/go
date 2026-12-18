package main

import (
	"net/http"
	"strconv"
)

func Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/rooms/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if e != nil || id <= 0 {
			fail(w, 400, "invalid_id")
			return
		}
		if id != 1 {
			fail(w, 404, "not_found")
			return
		}
		writeJSON(w, 200, Room{ID: 1, Name: "Cedar", Capacity: 4, PriceCents: 100})
	})
	return mux
}
