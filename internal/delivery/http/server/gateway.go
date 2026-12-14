package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/dz-market/protobuf/gen/go/gateway"

	"github.com/dz-market/api-gw/internal/delivery/http/server/middleware"
)

type Upstream struct {
	Name        string
	Conn        *grpc.ClientConn
	MaxBodySize int64
	Services    []string
}

type Gateway struct {
	mux *runtime.ServeMux
}

func NewGateway(ctx context.Context, upstreams []Upstream) (*Gateway, error) {
	gw := &Gateway{
		mux: runtime.NewServeMux(
			runtime.WithMetadata(
				func(ctx context.Context, _ *http.Request) metadata.MD {
					id := middleware.RequestIDFromContext(ctx)
					if id == "" {
						return nil
					}

					return metadata.Pairs("x-request-id", id)
				},
			),
			runtime.WithOutgoingHeaderMatcher(
				func(string) (string, bool) {
					return "", false
				},
			),
			runtime.WithOutgoingTrailerMatcher(
				func(string) (string, bool) {
					return "", false
				},
			),
		),
	}

	if err := gw.registerUpstreams(ctx, upstreams); err != nil {
		return nil, fmt.Errorf("register upstreams: %w", err)
	}

	return gw, nil
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mux.ServeHTTP(w, r)
}

func (g *Gateway) registerUpstreams(ctx context.Context, upstreams []Upstream) error {
	registered := make(map[string]string)

	for _, upstream := range upstreams {
		for _, service := range upstream.Services {
			if owner, ok := registered[service]; ok {
				return fmt.Errorf(
					"service %q is already registered by upstream %q, cannot register it for %q",
					service, owner, upstream.Name,
				)
			}

			register, ok := gateway.Lookup(service)
			if !ok {
				return fmt.Errorf("unknown service %q for upstream %q", service, upstream.Name)
			}

			if err := register(ctx, g.mux, upstream.Conn); err != nil {
				return fmt.Errorf("register service %q for upstream %q: %w", service, upstream.Name, err)
			}

			registered[service] = upstream.Name
		}
	}

	return nil
}

func (g *Gateway) writeInternalError(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Del("Content-Length")
	h.Del("Content-Encoding")
	h.Del("Set-Cookie")
	h.Set("Cache-Control", "no-store")

	_, outbound := runtime.MarshalerForRequest(g.mux, r)

	err := status.Error(codes.Internal, "internal error")

	runtime.HTTPError(r.Context(), g.mux, outbound, w, r, err)
}
