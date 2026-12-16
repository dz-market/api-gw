package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/dz-market/platform/logger"
	pjwt "github.com/dz-market/platform/security/jwt"

	"github.com/dz-market/api-gw/internal/config"
	"github.com/dz-market/api-gw/internal/delivery/http/server"
	"github.com/dz-market/api-gw/internal/infrastructure/security/jwt"
)

func Run(ctx context.Context, version string) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(ctx)
	if err != nil {
		return err
	}

	log, err := logger.New(
		logger.Options{
			Format: logger.Format(cfg.Log.Format),
			HandlerOptions: slog.HandlerOptions{
				Level: cfg.Log.Level,
			},
			Service: cfg.ServiceName,
			Version: version,
		},
	)
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}

	log.DebugContext(ctx, "configuration loaded")

	log.InfoContext(
		ctx, "service starting",
		slog.String("go_version", runtime.Version()),
		slog.Int("pid", os.Getpid()),
		slog.String("log_level", cfg.Log.Level.String()),
	)

	if err := run(ctx, cfg, log); err != nil {
		return err
	}

	log.InfoContext(ctx, "service stopped")

	return nil
}

func run(ctx context.Context, cfg config.Config, log *slog.Logger) error {
	publicKey, err := jwt.ParsePublicKey(cfg.JWT.PublicKeyPEM)
	if err != nil {
		return fmt.Errorf("load JWT public key: %w", err)
	}

	verifier, err := pjwt.NewVerifier(
		pjwt.VerifierOptions{
			PublicKey: publicKey,
			Issuer:    cfg.JWT.Issuer,
			Audience:  []string{cfg.JWT.Audience},
		},
	)
	if err != nil {
		return fmt.Errorf("create JWT verifier: %w", err)
	}

	upstreams, err := buildUpstreams(ctx, cfg.Upstreams, verifier, log)
	if err != nil {
		return fmt.Errorf("build upstreams: %w", err)
	}

	defer func() {
		if err := closeUpstreams(ctx, upstreams, log); err != nil {
			log.ErrorContext(ctx, "failed to close upstreams", slog.Any("err", err))
		}
	}()

	gw, err := server.NewGateway(ctx, upstreams)
	if err != nil {
		return fmt.Errorf("create gateway: %w", err)
	}

	log.InfoContext(ctx, "gateway initialized")

	mux := server.NewMux(gw, log)

	srv := server.New(
		server.Config{
			Addr:              cfg.HTTP.Addr,
			Handler:           mux,
			ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
			IdleTimeout:       cfg.HTTP.IdleTimeout,
			ShutdownTimeout:   cfg.HTTP.ShutdownTimeout,
		},
		log,
	)

	return srv.Run(ctx)
}
