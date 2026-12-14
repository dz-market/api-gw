package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"uuid"

	"github.com/dz-market/platform/logctx"
)

const HeaderRequestID = "X-Request-ID"

type requestIDKey struct{}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			id := incomingRequestID(r)

			ctx := context.WithValue(r.Context(), requestIDKey{}, id)
			ctx = logctx.With(ctx, slog.String("request_id", id))

			w.Header().Set(HeaderRequestID, id)

			next.ServeHTTP(w, r.WithContext(ctx))
		},
	)
}

func RequestIDFromContext(ctx context.Context) string {
	id, ok := ctx.Value(requestIDKey{}).(string)
	if !ok {
		return ""
	}

	return id
}

func incomingRequestID(r *http.Request) string {
	values := r.Header.Values(HeaderRequestID)

	if len(values) == 1 {
		if id, err := uuid.Parse(values[0]); err == nil && id != uuid.Nil() {
			return id.String()
		}
	}

	return uuid.New().String()
}
