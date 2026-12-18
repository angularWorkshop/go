package roombook

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"
)

func (a *App) Ready(ctx context.Context) bool {
	if a.stopping.Load() {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	return a.DB.PingContext(ctx) == nil
}
func (a *App) Log(event string) {
	a.logMu.Lock()
	defer a.logMu.Unlock()
	switch event {
	case "started", "shutdown", "probe":
	default:
		event = "redacted"
	}
	if a.Logger != nil {
		_ = json.NewEncoder(a.Logger).Encode(map[string]string{"event": event, "version": a.Version})
	}
}
func (a *App) Shutdown(ctx context.Context, s *http.Server) error {
	a.workMu.Lock()
	a.stopping.Store(true)
	a.workMu.Unlock()
	a.Log("shutdown")
	err := s.Shutdown(ctx)
	if err != nil {
		a.cancelWork()
		_ = s.Close()
	}
	finished := make(chan struct{})
	go func() { a.workers.Wait(); close(finished) }()
	select {
	case <-finished:
	case <-time.After(time.Second):
		return errors.New("request cleanup exceeded bounded grace")
	}
	a.cancelWork()
	closeErr := a.DB.Close()
	if err != nil {
		return err
	}
	return closeErr
}

// Register workers under the same lock that seals admission before Wait.
func (a *App) Track(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.workMu.Lock()
		if a.stopping.Load() {
			a.workMu.Unlock()
			problem(w, 503, "not_ready")
			return
		}
		a.workers.Add(1)
		a.workMu.Unlock()
		defer a.workers.Done()
		ctx, cancel := context.WithCancel(r.Context())
		stop := context.AfterFunc(a.workContext, cancel)
		defer stop()
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
