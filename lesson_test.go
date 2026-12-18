package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPanicBeforeCommit(t *testing.T) {
	w := httptest.NewRecorder()
	calls := 0
	Recovery(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("secret database failure") }), func(any) { calls++ }).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	var b map[string]any
	if w.Code != 500 || json.Unmarshal(w.Body.Bytes(), &b) != nil || strings.Contains(w.Body.String(), "secret") || calls != 1 {
		t.Fatal(w.Code, w.Body.String(), calls)
	}
}
func TestNormalErrorUnchanged(t *testing.T) {
	w := httptest.NewRecorder()
	Recovery(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(400); _, _ = w.Write([]byte("invalid")) }), func(any) { t.Fatal("ordinary error recovered") }).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 400 || w.Body.String() != "invalid" {
		t.Fatal(w.Code, w.Body.String())
	}
}
func TestNoRollbackAfterCommit(t *testing.T) {
	w := httptest.NewRecorder()
	aborted := false
	func() {
		defer func() { aborted = recover() == http.ErrAbortHandler }()
		Recovery(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(202)
			_, _ = w.Write([]byte("partial"))
			panic("late secret")
		}), func(any) {}).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	}()
	if !aborted {
		t.Fatal("late panic was silently reported as a successful response")
	}
	if w.Code != 202 || w.Body.String() != "partial" {
		t.Fatal(w.Code, w.Body.String())
	}
}
