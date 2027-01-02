package config

import (
	"log/slog"
	"time"

	pconfig "github.com/dz-market/platform/config"
	pjwt "github.com/dz-market/platform/security/jwt"
)

type Config struct {
	ServiceName string              `validate:"required"                                  yaml:"service_name"`
	HTTP        HTTP                `yaml:"http"`
	JWT         JWT                 `yaml:"jwt"`
	Upstreams   map[string]Upstream `validate:"required,min=1,dive,keys,required,endkeys" yaml:"upstreams"`
	Health      Health              `yaml:"health"`
	Log         Log                 `yaml:"log"`
}

type JWT struct {
	Issuer     string                         `validate:"required" yaml:"issuer"`
	Audience   string                         `validate:"required" yaml:"audience"`
	PublicKeys pconfig.Ref[pjwt.PublicKeySet] `validate:"required" yaml:"public_keys"`
}

type HTTP struct {
	Addr              string        `validate:"required" yaml:"addr"`
	ReadHeaderTimeout time.Duration `validate:"gt=0"     yaml:"read_header_timeout"`
	IdleTimeout       time.Duration `validate:"gt=0"     yaml:"idle_timeout"`
	ShutdownTimeout   time.Duration `validate:"gt=0"     yaml:"shutdown_timeout"`
}

type Upstream struct {
	Addr       string        `validate:"required"                            yaml:"addr"`
	RPCTimeout time.Duration `validate:"gt=0"                                yaml:"rpc_timeout"`
	Services   []string      `validate:"required,min=1,unique,dive,required" yaml:"services"`
	Middleware Middleware    `yaml:"middleware"`
}

type Middleware struct {
	JWT *JWTMiddleware `yaml:"jwt"`
}

type JWTMiddleware struct {
	Methods []string `validate:"required,min=1,unique,dive,required" yaml:"methods"`
}

type Health struct {
	Period            time.Duration `validate:"required,gt=0" yaml:"period"`
	Timeout           time.Duration `validate:"required,gt=0" yaml:"timeout"`
	FailureThreshold  int           `validate:"gte=0"         yaml:"failure_threshold"`
	RecoveryThreshold int           `validate:"gte=0"         yaml:"recovery_threshold"`
}

type Log struct {
	Level  slog.Level `yaml:"level"`
	Format string     `validate:"required,oneof=json text" yaml:"format"`
}
