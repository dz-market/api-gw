package bootstrap

import (
	"fmt"
	"slices"

	"google.golang.org/grpc"

	"github.com/dz-market/protobuf/gen/go/gateway"

	"github.com/dz-market/api-gw/internal/config"
	"github.com/dz-market/api-gw/internal/infrastructure/client/grpc/interceptor"
)

func buildInterceptors(u config.Upstream, verifier interceptor.TokenVerifier) ([]grpc.UnaryClientInterceptor, error) {
	var interceptors []grpc.UnaryClientInterceptor

	if cfg := u.Middleware.JWT; cfg != nil {
		for _, method := range cfg.Methods {
			service, ok := gateway.LookupMethod(method)
			if !ok {
				return nil, fmt.Errorf("unknown RPC method %q", method)
			}

			if !slices.Contains(u.Services, service) {
				return nil, fmt.Errorf("service %q is not registered for method %q", service, method)
			}
		}

		interceptors = append(interceptors, interceptor.JWT(verifier, cfg.Methods))
	}

	return interceptors, nil
}
