package main

import (
	"fmt"
	"net/http/httptest"
	"strings"
)

func main() {
	r := httptest.NewRequest("POST", "/api/v1/rooms", strings.NewReader(`{"name":" Cedar ","capacity":4,"priceCents":100}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	Create(NewStore()).ServeHTTP(w, r)
	fmt.Println(w.Code, w.Body.String())
}
