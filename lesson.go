package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

func FetchContext(ctx context.Context, client *http.Client, target string) (string, error) {
	if client == nil {
		return "", errors.New("missing HTTP client")
	}
	base, parseErr := url.Parse(target)
	if parseErr != nil || base.Host == "" || (base.Scheme != "http" && base.Scheme != "https") || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return "", errors.New("invalid configured target")
	}
	request, e := http.NewRequestWithContext(context.Background(), "GET", target, nil)
	if e != nil {
		return "", e
	}
	copyClient := *client
	copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, e := copyClient.Do(request)
	if e != nil {
		return "", fmt.Errorf("request failed: %w", e)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return "", fmt.Errorf("status %d", response.StatusCode)
	}
	raw, e := io.ReadAll(io.LimitReader(response.Body, 1025))
	if e != nil {
		return "", fmt.Errorf("body failed: %w", e)
	}
	if len(raw) > 1024 {
		return "", fmt.Errorf("body too large")
	}
	return string(raw), nil
}
func Proxy(client *http.Client, target string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, e := FetchContext(r.Context(), client, target)
		if e != nil {
			w.WriteHeader(502)
			return
		}
		_, _ = w.Write([]byte(body))
	})
}
