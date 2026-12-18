package main

import (
	"fmt"
	"net/http/httptest"
)

func main() {
	s := NewStore()
	_, _ = s.Save(0, Input{"Cedar", 4, 100})
	w := httptest.NewRecorder()
	List(s).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/rooms?limit=1", nil))
	fmt.Println(w.Code, w.Body.String())
}
