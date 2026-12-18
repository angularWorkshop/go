package main

import (
	"fmt"
	"net/http/httptest"
)

func main() {
	w := httptest.NewRecorder()
	BoundedCreate(NewStore()).ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/rooms", nil))
	fmt.Println(w.Code, w.Body.String())
}
