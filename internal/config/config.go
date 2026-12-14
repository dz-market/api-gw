package config

import (
	"log/slog"
	"time"

	pconfig "github.com/dz-market/platform/config"
)

type Config struct {
	ServiceName string              `validate:"required"                                  yaml:"service_name"`
	HTTP        HTTP                `yaml:"http"`
	Upstreams   map[string]Upstream `validate:"required,min=1,dive,keys,required,endkeys" yaml:"upstreams"`
	Log         Log                 `yaml:"log"`
}

type HTTP struct {
	Addr              string        `validate:"required" yaml:"addr"`
	ReadHeaderTimeout time.Duration `validate:"gt=0"     yaml:"read_header_timeout"`
	IdleTimeout       time.Duration `validate:"gt=0"     yaml:"idle_timeout"`
	ShutdownTimeout   time.Duration `validate:"gt=0"     yaml:"shutdown_timeout"`
}

type Upstream struct {
	Addr        string           `validate:"required"                            yaml:"addr"`
	RPCTimeout  time.Duration    `validate:"gt=0"                                yaml:"rpc_timeout"`
	MaxBodySize pconfig.ByteSize `validate:"required,minsize=1KB,maxsize=64MB"   yaml:"max_body_size"`
	Services    []string         `validate:"required,min=1,unique,dive,required" yaml:"services"`
}

type Log struct {
	Level  slog.Level `yaml:"level"`
	Format string     `validate:"required,oneof=json text" yaml:"format"`
}
