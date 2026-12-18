package main

import (
	"errors"
	"net/http"
)

type responseState struct {
	http.ResponseWriter
	committed bool
}

func (s *responseState) WriteHeader(code int) {
	if s.committed {
		return
	}
	s.committed = true
	s.ResponseWriter.WriteHeader(code)
}
func (s *responseState) Write(b []byte) (int, error) {
	if !s.committed {
		s.WriteHeader(200)
	}
	return s.ResponseWriter.Write(b)
}
func Recovery(next http.Handler, logPanic func(any)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state := &responseState{ResponseWriter: w}
		defer func() {
			if problem := recover(); problem != nil {
				if err, ok := problem.(error); ok && errors.Is(err, http.ErrAbortHandler) {
					panic(http.ErrAbortHandler)
				}
				logPanic(problem)
				if !state.committed {
					state.Header().Set("Content-Type", "application/json")
					state.WriteHeader(500)
					_, _ = state.Write([]byte(`{"error":{"code":"internal_error","message":"Request failed"}}`))
				} else {
					panic(http.ErrAbortHandler)
				}
			}
		}()
		state.WriteHeader(200)
		next.ServeHTTP(state, r)
	})
}
