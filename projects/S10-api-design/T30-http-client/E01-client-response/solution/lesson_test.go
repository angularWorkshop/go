package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type trackedBody struct {
	io.Reader
	closed bool
}

func (b *trackedBody) Close() error { b.closed = true; return nil }
func fakeClient(status int, body string) (*http.Client, *trackedBody) {
	b := &trackedBody{Reader: strings.NewReader(body)}
	return &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: status, Body: b, Header: make(http.Header), Request: r}, nil
	})}, b
}
func TestNonSuccessIsError(t *testing.T) {
	for _, status := range []int{302, 404, 503} {
		client, b := fakeClient(status, `{"name":"not success"}`)
		v, e := Fetch(client, "http://upstream.invalid")
		if e == nil || v.Name != "" || !b.closed {
			t.Fatal(status, v, e, b.closed)
		}
	}
}
func TestBodyClosed(t *testing.T) {
	for _, body := range []string{`{"name":"Cedar"}`, "{"} {
		client, b := fakeClient(200, body)
		_, _ = Fetch(client, "http://upstream.invalid")
		if !b.closed {
			t.Fatal("body leaked")
		}
	}
}
func TestConfiguredURLAndNoRedirect(t *testing.T) {
	hits := 0
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++ }))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, target.URL, 302) }))
	defer redirect.Close()
	if _, e := Fetch(redirect.Client(), redirect.URL); e == nil || hits != 0 {
		t.Fatal(e, hits)
	}
	client, _ := fakeClient(200, `{"name":"Cedar"}`)
	if _, e := Fetch(client, "file:///etc/passwd"); e == nil {
		t.Fatal("invalid configuration")
	}
	transportErr := errors.New("offline")
	client.Transport = transportFunc(func(*http.Request) (*http.Response, error) { return nil, transportErr })
	if _, e := Fetch(client, "http://upstream.invalid"); !errors.Is(e, transportErr) {
		t.Fatal(e)
	}
}
