package server

import (
	"net/http"

	"github.com/dz-market/api-gw/internal/delivery/http/handler"
)

func NewMux() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handler.Healthz)

	return mux
}
