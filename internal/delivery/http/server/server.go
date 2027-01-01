package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

type Config struct {
	Addr              string
	Handler           http.Handler
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

type Server struct {
	http            *http.Server
	shutdownTimeout time.Duration
	log             *slog.Logger
}

func New(cfg Config, log *slog.Logger) *Server {
	return &Server{
		http: &http.Server{
			Addr:              cfg.Addr,
			Handler:           cfg.Handler,
			ReadHeaderTimeout: cfg.ReadHeaderTimeout,
			IdleTimeout:       cfg.IdleTimeout,
		},
		shutdownTimeout: cfg.ShutdownTimeout,
		log:             log,
	}
}

func (s *Server) Run(ctx context.Context) error {
	var lc net.ListenConfig

	lis, err := lc.Listen(ctx, "tcp", s.http.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.http.Addr, err)
	}

	s.log.InfoContext(
		ctx, "http server listening",
		slog.String("addr", lis.Addr().String()),
	)

	return s.serve(ctx, lis)
}

func (s *Server) serve(ctx context.Context, lis net.Listener) error {
	done := make(chan error, 1)

	go func() {
		done <- s.http.Serve(lis)
	}()

	select {
	case err := <-done:
		_ = s.http.Close()

		return fmt.Errorf("serve http server: %w", err)

	case <-ctx.Done():
		s.log.InfoContext(
			ctx, "shutdown initiated",
			slog.Duration("timeout", s.shutdownTimeout),
		)
	}

	err := s.shutdown(ctx)

	<-done //nolint:errcheck // Only wait for Serve to return after shutdown.

	return err
}

func (s *Server) shutdown(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), s.shutdownTimeout)
	defer cancel()

	if err := s.http.Shutdown(ctx); err != nil {
		s.log.WarnContext(
			ctx, "graceful shutdown failed, forcing close",
			slog.Any("err", err),
		)

		_ = s.http.Close()

		return fmt.Errorf("shutdown http server: %w", err)
	}

	s.log.InfoContext(ctx, "http server stopped")

	return nil
}
