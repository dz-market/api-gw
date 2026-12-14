package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
)

func Recovery(log *slog.Logger, onPanic http.HandlerFunc) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				rw, ok := w.(*responseWriter)
				if !ok {
					rw = &responseWriter{
						ResponseWriter: w,
					}
				}

				defer func(ctx context.Context) {
					p := recover()
					if p == nil {
						return
					}

					if err, ok := p.(error); ok && errors.Is(err, http.ErrAbortHandler) {
						panic(http.ErrAbortHandler)
					}

					log.ErrorContext(
						ctx, "panic recovered",
						slog.Any("panic", p),
						slog.String("stack", string(debug.Stack())),
					)

					onPanic(rw, r)
				}(r.Context())

				next.ServeHTTP(rw, r)
			},
		)
	}
}
