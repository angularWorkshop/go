package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	rb "example.com/roombook"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

var version = "author-local"

func main() {
	if len(os.Args) > 1 && os.Args[1] == "uid" {
		fmt.Printf("%d:%d\n", os.Getuid(), os.Getgid())
		return
	}
	if len(os.Args) > 2 && os.Args[1] == "probe" {
		method, body, access := "GET", "", ""
		if len(os.Args) > 3 {
			method = os.Args[3]
		}
		if len(os.Args) > 4 {
			body = os.Args[4]
		}
		if len(os.Args) > 5 {
			access = os.Args[5]
		}
		r, err := http.NewRequest(method, os.Args[2], strings.NewReader(body))
		if err != nil {
			os.Exit(2)
		}
		r.Header.Set("Content-Type", "application/json")
		if access != "" {
			r.Header.Set("Authorization", "Bearer "+access)
		}
		client := &http.Client{Timeout: 2 * time.Second}
		response, err := client.Do(r)
		if err != nil {
			os.Exit(2)
		}
		defer response.Body.Close()
		data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
		if err != nil {
			os.Exit(2)
		}
		_ = json.NewEncoder(os.Stdout).Encode(struct {
			Status int
			Body   string
		}{response.StatusCode, string(data)})
		return
	}
	key, err := base64.RawStdEncoding.DecodeString(os.Getenv("ROOMBOOK_KEY"))
	if err != nil || len(key) < 32 {
		log.Fatal("invalid key configuration")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	a, err := rb.NewApp(ctx, os.Getenv("ROOMBOOK_DSN"), key, os.Getenv("ROOMBOOK_ORIGIN"), version, os.Stdout)
	cancel()
	if err != nil {
		log.Fatal("startup dependency failure")
	}
	a.Log("started")
	s := a.Server(":8080")
	// Explicit failure injection for the temporary author-owned release lab only.
	if os.Getenv("ROOMBOOK_LAB_FAIL_READY") == "1" {
		handler := s.Handler
		s.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/health/ready" {
				http.Error(w, "lab candidate unavailable", 503)
				return
			}
			handler.ServeHTTP(w, r)
		})
	}
	done := make(chan os.Signal, 1)
	signal.Notify(done, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Print("server failure")
			done <- syscall.SIGTERM
		}
	}()
	<-done
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = a.Shutdown(ctx, s); err != nil {
		log.Print("shutdown deadline")
	}
}

var _ = rand.Reader
