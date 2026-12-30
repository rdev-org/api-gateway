package config

import (
	"os"

	"github.com/joho/godotenv"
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
		Host:         getEnv("HOST", "localhost"),
		Port:         getEnv("PORT", "8200"),
		UserGRPCAddr: getEnv("USER_GRPC_ADDR", "localhost:50051"),
	}, nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
