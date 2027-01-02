package bootstrap

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/dz-market/platform/resilience/health"

	"github.com/dz-market/api-gw/internal/config"
)

func buildHealth(cfg config.Health, checkConfig func(context.Context) error, log *slog.Logger) (*health.Checker, error) {
	checker, err := health.New(
		health.Options{
			Period:            cfg.Period,
			Timeout:           cfg.Timeout,
			FailureThreshold:  cfg.FailureThreshold,
			RecoveryThreshold: cfg.RecoveryThreshold,
			OnReadyChange: func(ready bool) {
				log.Info("service readiness changed", slog.Bool("ready", ready))
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("create health checker: %w", err)
	}

	if err := checker.Register("config", health.DependencyOptions{}, checkConfig); err != nil {
		return nil, fmt.Errorf("register config manager health checker: %w", err)
	}

	return checker, nil
}
