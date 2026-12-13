package config

import (
	"log/slog"
	"time"
)

type Config struct {
	ServiceName string `yaml:"service_name"`
	HTTP        HTTP   `yaml:"http"`
	Log         Log    `yaml:"log"`
}

type HTTP struct {
	Addr              string        `validate:"required" yaml:"addr"`
	ReadHeaderTimeout time.Duration `validate:"gt=0"     yaml:"read_header_timeout"`
	IdleTimeout       time.Duration `validate:"gt=0"     yaml:"idle_timeout"`
	ShutdownTimeout   time.Duration `validate:"gt=0"     yaml:"shutdown_timeout"`
}

type Log struct {
	Level  slog.Level `yaml:"level"`
	Format string     `validate:"required,oneof=json text" yaml:"format"`
}
