package main

import (
	"net/http"
	"time"
)

func Middleware(next http.Handler, nextID func() string, record func(string, time.Duration)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		valid := len(r.Header.Values("X-Request-ID")) == 1 && len(id) >= 1 && len(id) <= 64
		for _, c := range id {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
				valid = false
			}
		}
		if !valid && id == "" {
			id = nextID()
		}
		w.Header().Set("X-Request-ID", id)
		start := time.Now()
		defer func() { record(id, time.Since(start)) }()
		next.ServeHTTP(w, r)
	})
}
