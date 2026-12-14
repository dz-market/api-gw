package server

import (
	"net/http"

	"github.com/dz-market/api-gw/internal/delivery/http/handler"
)

func NewMux(gateway http.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handler.Healthz)
	mux.Handle("/", gateway)

	return mux
}
