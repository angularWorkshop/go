package main

import (
	"fmt"
	"net/http/httptest"
)

func main() {
	w := httptest.NewRecorder()
	Routes().ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/rooms/1", nil))
	fmt.Println(w.Code, w.Body.String())
}
