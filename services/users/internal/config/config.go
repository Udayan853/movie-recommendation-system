package config

import (
	"os"
	"log/slog"
)

type Config struct{
	USERS_BIND_ADDR string
	USERS_PORT string
	MONGO_USERNAME string
	MONGO_PASSWORD string
	MONGO_HOST string
	MONGO_PORT string
	JWT_SECRET string
	Logger *slog.Logger
}

func Load() *Config{
	conf := Config{
		USERS_BIND_ADDR: os.Getenv("USERS_BIND_ADDR"),
		USERS_PORT: os.Getenv("USERS_PORT"),
		MONGO_USERNAME: os.Getenv("MONGO_USERNAME"),
		MONGO_HOST: os.Getenv("MONGO_HOST"),
		MONGO_PORT: os.Getenv("MONGO_PORT"),
		MONGO_PASSWORD: os.Getenv("MONGO_PASSWORD"),
		JWT_SECRET: os.Getenv("JWT_SECRET"),
		Logger: slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}

	return &conf
}
