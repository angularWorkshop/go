package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var ErrTooLarge = errors.New("upstream body too large")

type Venue struct {
	Name string `json:"name"`
}

func FetchBounded(client *http.Client, baseURL string, timeout time.Duration, maxBytes int64) (Venue, error) {
	if timeout <= 0 || maxBytes < 1 || maxBytes > 1<<20 {
		return Venue{}, errors.New("invalid bounds")
	}
	if client == nil {
		return Venue{}, errors.New("missing HTTP client")
	}
	base, e := url.Parse(baseURL)
	if e != nil || base.Scheme != "http" && base.Scheme != "https" || base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return Venue{}, errors.New("invalid configured URL")
	}
	base.Path = strings.TrimRight(base.Path, "/") + "/venue"
	copyClient := *client
	if copyClient.Timeout == 0 || copyClient.Timeout > timeout {
		copyClient.Timeout = timeout
	}
	copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, e := copyClient.Get(base.String())
	if e != nil {
		return Venue{}, fmt.Errorf("upstream request: %w", e)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return Venue{}, fmt.Errorf("upstream status %d", response.StatusCode)
	}
	raw, e := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if e != nil {
		return Venue{}, fmt.Errorf("upstream read: %w", e)
	}
	if int64(len(raw)) > maxBytes {
		return Venue{}, ErrTooLarge
	}
	var venue Venue
	if e = json.Unmarshal(raw, &venue); e != nil {
		return Venue{}, fmt.Errorf("upstream JSON: %w", e)
	}
	if strings.TrimSpace(venue.Name) == "" {
		return Venue{}, errors.New("empty venue")
	}
	return venue, nil
}
