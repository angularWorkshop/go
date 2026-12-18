package roombook

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func SessionEndpoint(s *SessionStore, key []byte, now func() time.Time) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(401)
			_, _ = w.Write([]byte("{\"error\":{\"code\":\"unauthorized\",\"message\":\"authentication required\"}}"))
			return
		}
		c, e := VerifyToken(strings.TrimPrefix(header, "Bearer "), key, now(), s)
		if e != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(401)
			_, _ = w.Write([]byte("{\"error\":{\"code\":\"unauthorized\",\"message\":\"authentication required\"}}"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		_ = json.NewEncoder(w).Encode(map[string]string{"userId": c.Subject})
	})
}
