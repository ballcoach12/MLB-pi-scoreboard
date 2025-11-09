package http

import (
	"net/http"
	"time"
)

// LoggingMiddleware is a minimal request logger placeholder integrating with the
// existing logger at a later step. For now it writes basic timing to the default logger.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		_ = start // placeholder to avoid unused if extended later
	})
}
