package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(`{"name":"Cedar"}`)) }))
	defer server.Close()
	v, e := Fetch(server.Client(), server.URL)
	fmt.Println(v.Name, e)
}
