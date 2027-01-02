package config

import (
	"context"
	"fmt"

	pconfig "github.com/dz-market/platform/config"
	vaultresolver "github.com/dz-market/platform/config/resolver/vault"
)

const envPath = ".env"

func Load(ctx context.Context) (Config, *pconfig.Manager, error) {
	env, err := pconfig.LoadEnv(envPath)
	if err != nil {
		return Config{}, nil, fmt.Errorf("load env: %w", err)
	}

	vaultClient, err := newVaultClient(env)
	if err != nil {
		return Config{}, nil, err
	}

	return pconfig.LoadWithManager[Config](
		ctx,
		pconfig.Options{},
		pconfig.WithEnv(env),
		pconfig.WithResolver(
			"vault",
			vaultresolver.New(vaultClient),
			pconfig.WithRetry(retryVault),
		),
	)
}
