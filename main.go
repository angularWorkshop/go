package main

import (
	"fmt"
	"net/http/httptest"
)

func main() {
	w := httptest.NewRecorder()
	Health(w, httptest.NewRequest("GET", "/health", nil))
	fmt.Println(w.Code, w.Body.String())
}
