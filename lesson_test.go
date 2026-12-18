package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAdmissionAndDeadline(t *testing.T) {
	var l Lifecycle
	if !l.Start() {
		t.Fatal("initial")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !errors.Is(l.Shutdown(ctx), context.Canceled) {
		t.Fatal("ignored active work")
	}
	if l.Start() {
		t.Fatal("late body admitted")
	}
	l.Done()
	if l.Shutdown(context.Background()) != nil {
		t.Fatal("did not drain")
	}
}

type fakeServer struct {
	err      error
	forced   bool
	deadline bool
}

func (s *fakeServer) Shutdown(c context.Context) error { _, s.deadline = c.Deadline(); return s.err }
func (s *fakeServer) Close() error                     { s.forced = true; return nil }
func TestStopOrderAndTimeout(t *testing.T) {
	for _, fail := range []bool{false, true} {
		var l Lifecycle
		events := []string{}
		s := new(fakeServer)
		if fail {
			s.err = context.DeadlineExceeded
		}
		e := Stop(context.Background(), 50*time.Millisecond, &l, s, func() { events = append(events, "cancel") }, func() { events = append(events, "join") }, func() error { events = append(events, "pool"); return nil })
		if (e != nil) != fail || s.forced != fail || !s.deadline {
			t.Fatal(e, s)
		}
		if len(events) != 3 || events[0] != "cancel" || events[1] != "join" || events[2] != "pool" || l.Start() {
			t.Fatal(events)
		}
	}
}
func TestShortHTTPFinishes(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(entered)
		<-release
		_, _ = io.WriteString(w, "completed")
	}))
	server.Start()
	defer server.Close()
	response := make(chan error, 1)
	go func() {
		r, e := http.Get(server.URL)
		if e == nil {
			defer r.Body.Close()
			b, err := io.ReadAll(r.Body)
			e = err
			if string(b) != "completed" {
				e = errors.New("truncated response")
			}
		}
		response <- e
	}()
	<-entered
	var l Lifecycle
	cancelled := make(chan struct{})
	stopped := make(chan error, 1)
	go func() {
		stopped <- Stop(context.Background(), time.Second, &l, server.Config, func() { close(cancelled) }, func() {}, func() error { return nil })
	}()
	<-cancelled
	close(release)
	if e := <-response; e != nil {
		t.Fatal(e)
	}
	if e := <-stopped; e != nil {
		t.Fatal(e)
	}
}
