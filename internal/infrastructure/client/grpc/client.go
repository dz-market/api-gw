package grpc

import (
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/dz-market/api-gw/internal/infrastructure/client/grpc/interceptor"
)

type Options struct {
	Addr       string
	RPCTimeout time.Duration
}

func New(opts Options) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(
		opts.Addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithChainUnaryInterceptor(
			interceptor.Timeout(opts.RPCTimeout),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create grpc client %q: %w", opts.Addr, err)
	}

	return conn, nil
}
