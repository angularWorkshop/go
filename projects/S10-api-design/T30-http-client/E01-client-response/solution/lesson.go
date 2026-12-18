package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type Venue struct {
	Name string `json:"name"`
}

func Fetch(client *http.Client, baseURL string) (Venue, error) {
	if client == nil {
		return Venue{}, errors.New("missing HTTP client")
	}
	base, e := url.Parse(baseURL)
	if e != nil || base.Scheme != "http" && base.Scheme != "https" || base.Host == "" || base.User != nil || base.RawQuery != "" || base.Fragment != "" {
		return Venue{}, errors.New("invalid configured base URL")
	}
	base.Path = strings.TrimRight(base.Path, "/") + "/venue"
	copyClient := *client
	copyClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, e := copyClient.Get(base.String())
	if e != nil {
		return Venue{}, fmt.Errorf("upstream request: %w", e)
	}
	defer response.Body.Close()
	if response.StatusCode != 200 {
		return Venue{}, fmt.Errorf("upstream status %d", response.StatusCode)
	}
	var venue Venue
	decoder := json.NewDecoder(response.Body)
	if e = decoder.Decode(&venue); e != nil {
		return Venue{}, fmt.Errorf("upstream JSON: %w", e)
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return Venue{}, errors.New("unexpected trailing upstream data")
	}
	if strings.TrimSpace(venue.Name) == "" {
		return Venue{}, errors.New("empty upstream name")
	}
	return venue, nil
}
