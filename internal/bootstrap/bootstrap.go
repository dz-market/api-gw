package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	pconfig "github.com/dz-market/platform/config"
	"github.com/dz-market/platform/logger"

	"github.com/dz-market/api-gw/internal/config"
	"github.com/dz-market/api-gw/internal/delivery/http/server"
)

func Run(ctx context.Context, version string) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := pconfig.Load[config.Config](ctx)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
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
		slog.String("http_addr", cfg.HTTP.Addr),
		slog.String("log_level", cfg.Log.Level.String()),
	)

	srv := server.New(
		server.Config{
			Addr:              cfg.HTTP.Addr,
			Handler:           server.NewMux(),
			ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout,
			IdleTimeout:       cfg.HTTP.IdleTimeout,
			ShutdownTimeout:   cfg.HTTP.ShutdownTimeout,
		},
	)

	if err := srv.Run(ctx); err != nil {
		return err
	}

	log.InfoContext(ctx, "service stopped")

	return nil
}
