package config

import (
	"os"
	"log/slog"
)

type Config struct{
	MOVIES_HOST  string
	MOVIES_PORT  string
	POSTGRES_URL string
	Logger       *slog.Logger
}

func Load() *Config{
	conf := &Config{
		MOVIES_HOST: os.Getenv("MOVIES_HOST"),
		MOVIES_PORT: os.Getenv("MOVIES_PORT"),
		POSTGRES_URL: os.Getenv("POSTGRES_URL"),
		Logger: slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}
	return conf
}
