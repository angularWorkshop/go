package main

import (
	"context"
	"net/http"
	"testing"
	"time"
)

func TestSeparateBudgets(t *testing.T) {
	h := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})
	s := NewServer("127.0.0.1:0", h)
	if s.Addr != "127.0.0.1:0" || s.Handler == nil || s.ReadHeaderTimeout != 2*time.Second || s.ReadTimeout != 5*time.Second || s.WriteTimeout != 8*time.Second || s.IdleTimeout != 30*time.Second {
		t.Fatal(s)
	}
	child, stop := UpstreamContext(context.Background())
	defer stop()
	d, ok := child.Deadline()
	if !ok || time.Until(d) > 1500*time.Millisecond || time.Until(d) < time.Second {
		t.Fatal("wrong upstream budget")
	}
	parent, cancel := context.WithCancel(context.Background())
	child, done := UpstreamContext(parent)
	defer done()
	cancel()
	<-child.Done()
	if child.Err() != context.Canceled {
		t.Fatal("lost parent")
	}
	early, c := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer c()
	bounded, b := UpstreamContext(early)
	defer b()
	ed, _ := early.Deadline()
	bd, _ := bounded.Deadline()
	if !bd.Equal(ed) {
		t.Fatal("extended parent")
	}
}
