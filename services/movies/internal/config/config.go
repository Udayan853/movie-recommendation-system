package config

import (
	"os"
	"log/slog"
)

type Config struct{
	MOVIES_BIND_ADDR  string
	MOVIES_PORT       string
	POSTGRES_HOST     string
	POSTGRES_USER     string
	POSTGRES_PASSWORD string
	POSTGRES_DB       string
	POSTGRES_PORT     string
	Logger            *slog.Logger
}

func Load() *Config{
	conf := &Config{
		MOVIES_BIND_ADDR: os.Getenv("MOVIES_BIND_ADDR"),
		MOVIES_PORT: os.Getenv("MOVIES_PORT"),
		POSTGRES_HOST: os.Getenv("POSTGRES_HOST"),
		POSTGRES_USER: os.Getenv("POSTGRES_USER"),
		POSTGRES_PORT: os.Getenv("POSTGRES_PORT"),
		POSTGRES_PASSWORD: os.Getenv("POSTGRES_PASSWORD"),
		POSTGRES_DB: os.Getenv("POSTGRES_DB"),
		Logger: slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}
	return conf
}
