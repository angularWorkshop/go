package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"name":"Cedar"}`)) }))
	defer s.Close()
	v, e := FetchBounded(s.Client(), s.URL, time.Second, 100)
	fmt.Println(v.Name, e)
}
