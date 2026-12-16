package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"

	"github.com/dz-market/api-gw/internal/config"
	"github.com/dz-market/api-gw/internal/delivery/http/server"
	grpcclient "github.com/dz-market/api-gw/internal/infrastructure/client/grpc"
	"github.com/dz-market/api-gw/internal/infrastructure/client/grpc/interceptor"
)

func buildUpstreams(
	ctx context.Context, cfg map[string]config.Upstream,
	verifier interceptor.TokenVerifier, log *slog.Logger,
) ([]server.Upstream, error) {
	upstreams := make([]server.Upstream, 0, len(cfg))

	for _, name := range slices.Sorted(maps.Keys(cfg)) {
		u := cfg[name]

		interceptors, err := buildInterceptors(u, verifier)
		if err != nil {
			return nil, errors.Join(
				fmt.Errorf("build interceptors for upstream %q: %w", name, err),
				closeUpstreams(ctx, upstreams, log),
			)
		}

		conn, err := grpcclient.New(
			grpcclient.Options{
				Addr:         u.Addr,
				RPCTimeout:   u.RPCTimeout,
				Interceptors: interceptors,
			},
		)
		if err != nil {
			return nil, errors.Join(
				fmt.Errorf("initialize upstream %q: %w", name, err),
				closeUpstreams(ctx, upstreams, log),
			)
		}

		log.InfoContext(
			ctx, "upstream initialized",
			slog.String("upstream", name),
			slog.String("target", u.Addr),
		)

		upstreams = append(
			upstreams, server.Upstream{
				Name:     name,
				Conn:     conn,
				Services: u.Services,
			},
		)
	}

	return upstreams, nil
}

func closeUpstreams(ctx context.Context, upstreams []server.Upstream, log *slog.Logger) error {
	var errs []error

	for _, u := range upstreams {
		if err := u.Conn.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close upstream %q: %w", u.Name, err))

			continue
		}

		log.InfoContext(
			ctx, "upstream closed",
			slog.String("upstream", u.Name),
		)
	}

	return errors.Join(errs...)
}
