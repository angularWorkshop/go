package main

import (
	"context"
	"fmt"
	"net/http"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, e := FetchContext(ctx, http.DefaultClient, "http://127.0.0.1:1")
	fmt.Println(e != nil)
}
