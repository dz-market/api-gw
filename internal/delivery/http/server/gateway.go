package server

import (
	"context"
	"fmt"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"

	"github.com/dz-market/protobuf/gen/go/gateway"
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
		mux: runtime.NewServeMux(),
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
