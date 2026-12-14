package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

func Logging(log *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				start := time.Now()
				rw := &responseWriter{
					ResponseWriter: w,
				}
				completed := false

				defer func(ctx context.Context) {
					code := rw.Status()
					msg := "http request completed"
					level := logLevel(r.URL.Path, code)

					if !completed {
						code = rw.status
						msg = "http request aborted"
						level = slog.LevelWarn
					}

					log.LogAttrs(
						ctx, level, msg,
						slog.String("http.method", r.Method),
						slog.String("http.path", r.URL.Path),
						slog.Int("http.status", code),
						slog.Duration("duration", time.Since(start)),
					)
				}(r.Context())

				next.ServeHTTP(rw, r)

				completed = true
			},
		)
	}
}

func logLevel(path string, code int) slog.Level {
	switch {
	case code == http.StatusForbidden,
		code == http.StatusTooManyRequests,
		code == http.StatusBadGateway,
		code == http.StatusServiceUnavailable,
		code == http.StatusGatewayTimeout:
		return slog.LevelWarn

	case code >= 500:
		return slog.LevelError

	case code < 400 && (path == "/healthz" || path == "/readyz"):
		return slog.LevelDebug

	default:
		return slog.LevelInfo
	}
}
