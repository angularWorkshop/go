package main

import (
	"fmt"
	"net/http/httptest"
)

func main() {
	w := httptest.NewRecorder()
	CRUD(NewStore()).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/rooms", nil))
	fmt.Println(w.Code, w.Body.String())
}
