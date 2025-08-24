package config

import (
	"os"
	"log/slog"
)

type Config struct{
	RECOMMENDATION_BIND_ADDR string
	RECOMMENDATION_PORT string
	MOVIES_HOST string
	MOVIES_PORT string
	USERS_HOST string
	USERS_PORT string
	Logger *slog.Logger
}

func Load() *Config{
	conf := &Config{
		RECOMMENDATION_BIND_ADDR: os.Getenv("RECOMMENDATION_BIND_ADDR"),
		RECOMMENDATION_PORT: os.Getenv("RECOMMENDATION_PORT"),
		USERS_HOST: os.Getenv("USERS_HOST"),
		USERS_PORT: os.Getenv("USERS_PORT"),
		MOVIES_HOST: os.Getenv("MOVIES_HOST"),
		MOVIES_PORT: os.Getenv("MOVIES_PORT"),
		Logger: slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}
	return conf
}
