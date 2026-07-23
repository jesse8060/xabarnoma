package middleware

import (
	"net/http"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/hlog"
)

func RequestLogger(log zerolog.Logger) func(handler http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		accessLogged := hlog.AccessHandler(func(r *http.Request, status, size int, duration time.Duration) {
			logger := hlog.FromRequest(r)
			event := logger.Info()

			if status >= 500 {
				event = logger.Error()
			}
			event.
				Str("method", r.Method).
				Str("path", r.URL.Path).
				Str("remote_addr", r.RemoteAddr).
				Int("status", status).
				Dur("duration_ms", duration).
				Msg("http request")
		})(next)
		return hlog.NewHandler(log)(accessLogged)
	}
}
