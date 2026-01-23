package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	GRPCPort int
	NatsURL  string
}

func Load() (*Config, error) {
	// Load .env if present; ignore errors to allow container/env overrides
	_ = godotenv.Load()

	cfg := &Config{}

	cfg.GRPCPort = intFromEnv("GRPC_PORT", 50051)
	cfg.NatsURL = strFromEnv("NATS_URL", "nats://localhost:4222")

	return cfg, nil
}

func strFromEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func intFromEnv(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
