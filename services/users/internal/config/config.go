package config

import (
	"os"
	"log/slog"
)

type Config struct{
	USERS_HOST string
	USERS_PORT string
	MONGO_URL string
	Logger *slog.Logger
}

func Load() *Config{
	conf := Config{
		USERS_HOST: os.Getenv("USERS_HOST"),
		USERS_PORT: os.Getenv("USERS_PORT"),
		MONGO_URL: os.Getenv("MONGO_URL"),
		Logger: slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}

	return &conf
}
