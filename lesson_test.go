package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type trip func(*http.Request) (*http.Response, error)

func (f trip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestCancellationInterruptsWait(t *testing.T) {
	entered := make(chan struct{})
	client := &http.Client{Transport: trip(func(r *http.Request) (*http.Response, error) {
		close(entered)
		select {
		case <-r.Context().Done():
			return nil, r.Context().Err()
		case <-time.After(time.Second):
			return nil, errors.New("context was not propagated")
		}
	})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { _, e := FetchContext(ctx, client, "http://upstream.invalid"); done <- e }()
	<-entered
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("cancellation ignored")
	}
}
func TestDeadlineCause(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	client := &http.Client{Transport: trip(func(r *http.Request) (*http.Response, error) {
		if e := r.Context().Err(); e != nil {
			return nil, e
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("wrong")), Header: make(http.Header)}, nil
	})}
	if _, e := FetchContext(ctx, client, "http://upstream.invalid"); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal(e)
	}
}
func TestRequestContextPassedThrough(t *testing.T) {
	type key struct{}
	ctx := context.WithValue(context.Background(), key{}, "request-marker")
	client := &http.Client{Transport: trip(func(r *http.Request) (*http.Response, error) {
		if r.Context().Value(key{}) != "request-marker" {
			t.Error("replaced request context")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok")), Header: make(http.Header)}, nil
	})}
	w := httptest.NewRecorder()
	Proxy(client, "http://upstream.invalid").ServeHTTP(w, httptest.NewRequest("GET", "/proxy", nil).WithContext(ctx))
	if w.Code != 200 || w.Body.String() != "ok" {
		t.Fatal(w.Code, w.Body.String())
	}
}
