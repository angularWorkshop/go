package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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
func TestTimeoutBound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer server.Close()
	start := time.Now()
	v, e := FetchBounded(server.Client(), server.URL, 40*time.Millisecond, 100)
	if e == nil || v.Name != "" || time.Since(start) > time.Second {
		t.Fatal(v, e, time.Since(start))
	}
}
func TestOversizeNotTruncated(t *testing.T) {
	for _, body := range []string{`{"name":"Oak"}` + strings.Repeat(" ", 100), strings.Repeat("x", 30)} {
		client, b := fakeClient(200, body)
		v, e := FetchBounded(client, "http://upstream.invalid", time.Second, 20)
		if !errors.Is(e, ErrTooLarge) || v.Name != "" || !b.closed {
			t.Fatal(v, e, b.closed)
		}
	}
}
func TestFailuresNotEmptySuccess(t *testing.T) {
	client, _ := fakeClient(200, "{")
	if v, e := FetchBounded(client, "http://upstream.invalid", time.Second, 100); e == nil || v.Name != "" {
		t.Fatal(v, e)
	}
	cause := errors.New("transport refused")
	client.Transport = transportFunc(func(*http.Request) (*http.Response, error) { return nil, cause })
	if _, e := FetchBounded(client, "http://upstream.invalid", time.Second, 100); !errors.Is(e, cause) {
		t.Fatal(e)
	}
}
