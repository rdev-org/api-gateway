package config

import (
	"github.com/joho/godotenv"
	"github.com/rdev-org/helpers/app"
)

type (
	Config struct {
		Host string
		Port string

		UserGRPCAddr string
	}
)

func Load() (*Config, error) {
	_ = godotenv.Load()

	return &Config{
		Host:         app.GetEnv("HOST", "localhost"),
		Port:         app.GetEnv("PORT", "8200"),
		UserGRPCAddr: app.GetEnv("USER_GRPC_ADDR", "localhost:50051"),
	}, nil
}
