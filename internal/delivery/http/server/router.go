package server

import (
	"log/slog"
	"net/http"

	"github.com/dz-market/api-gw/internal/delivery/http/handler"
	"github.com/dz-market/api-gw/internal/delivery/http/server/middleware"
)

func NewMux(gateway *Gateway, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handler.Healthz)
	mux.Handle("/", gateway)

	return middleware.Chain(
		mux,
		middleware.RequestID,
		middleware.Logging(log),
		middleware.Recovery(log, gateway.writeInternalError),
	)
}
