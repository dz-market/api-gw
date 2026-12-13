package config

import (
	"log/slog"
)

type Config struct {
	ServiceName string `yaml:"service_name"`
	HTTP        HTTP   `yaml:"http"`
	Log         Log    `yaml:"log"`
}

type HTTP struct {
	Addr string `validate:"required" yaml:"addr"`
}

type Log struct {
	Level  slog.Level `yaml:"level"`
	Format string     `validate:"required,oneof=json text" yaml:"format"`
}
