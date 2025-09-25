package config

import (
	"os"
	"log/slog"
)

type Config struct{
	API_GATEWAY_BIND_ADDR string
	API_GATEWAY_PORT string
	MOVIES_HOST string
	MOVIES_PORT string
	USERS_HOST string
	USERS_PORT string
	RECOMMENDATION_HOST string
	RECOMMENDATION_PORT string
	JWT_SECRET string
	Logger *slog.Logger
}

func Load() *Config{
	conf := &Config{
		API_GATEWAY_BIND_ADDR: os.Getenv("API_GATEWAY_BIND_ADDR"),
		API_GATEWAY_PORT: os.Getenv("API_GATEWAY_PORT"),
		MOVIES_HOST: os.Getenv("MOVIES_HOST"),
		MOVIES_PORT: os.Getenv("MOVIES_PORT"),
		USERS_HOST: os.Getenv("USERS_HOST"),
		USERS_PORT: os.Getenv("USERS_PORT"),
		RECOMMENDATION_HOST: os.Getenv("RECOMMENDATION_HOST"),
		RECOMMENDATION_PORT: os.Getenv("RECOMMENDATION_PORT"),
		JWT_SECRET: os.Getenv("JWT_SECRET"),
		Logger: slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}

	return conf
}
