package main

import (
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func List(s *Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q, queryError := url.ParseQuery(r.URL.RawQuery)
		if queryError != nil {
			fail(w, 400, "invalid_query")
			return
		}
		for key, values := range q {
			if !slices.Contains([]string{"q", "minCapacity", "sort", "limit", "offset"}, key) || len(values) != 1 {
				fail(w, 400, "invalid_query")
				return
			}
		}
		parse := func(key string, def, min, max int) (int, bool) {
			raw, ok := q[key]
			if !ok {
				return def, true
			}
			n, e := strconv.Atoi(raw[0])
			return n, e == nil && n >= min && n <= max
		}
		minimum, ok := parse("minCapacity", 1, 1, 1000)
		if !ok {
			fail(w, 400, "invalid_query")
			return
		}
		limit, ok := parse("limit", 20, 1, 50)
		if !ok {
			fail(w, 400, "invalid_query")
			return
		}
		offset, ok := parse("offset", 0, 0, int(^uint(0)>>1))
		if !ok {
			fail(w, 400, "invalid_query")
			return
		}
		order := q.Get("sort")
		if order == "" {
			order = "name"
		}
		if order != "name" && order != "price" {
			fail(w, 400, "invalid_query")
			return
		}
		needle := strings.ToLower(strings.TrimSpace(q.Get("q")))
		items := []Room{}
		for _, item := range s.Snapshot() {
			if item.Capacity >= minimum && strings.Contains(item.NameKey, needle) {
				items = append(items, item)
			}
		}
		sort.Slice(items, func(i, j int) bool {
			a, b := items[i], items[j]
			if order == "price" {
				if a.PriceCents != b.PriceCents {
					return a.PriceCents < b.PriceCents
				}
			} else if a.NameKey != b.NameKey {
				return a.NameKey < b.NameKey
			}
			return a.ID < b.ID
		})
		total := len(items)
		if offset > total {
			offset = total
		}
		end := total
		if limit < total-offset {
			end = offset + limit
		}
		writeJSON(w, 200, map[string]any{"items": items[offset:end], "total": len(items[offset:end])})
	})
}
