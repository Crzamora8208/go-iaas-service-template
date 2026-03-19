package config

import (
	"os"

	"github.com/joho/godotenv"
)

// -----------------------------------------------------------------------------
// 🚨 ARCHITECTURE BLUEPRINT & RULES FOR AI AGENTS 🚨
// -----------------------------------------------------------------------------
// This Config file dictates the environment variables necessary for the service.
// 1. You MUST pick a unique, unused port for GRPC_ADDR out of the 501xx range.
// 2. You MUST define a distinct Postgres database name for DB_NAME.
// 3. Do not modify the PostgresDSN format, it strictly expects these 6 attributes.
// -----------------------------------------------------------------------------

type Config struct {
	GRPCAddr   string
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	DBSSLMode  string
	NatsURL    string
}

func Load() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		GRPCAddr:   getEnv("GRPC_ADDR", "0.0.0.0:50199"), // Placeholder dummy port
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBName:     getEnv("DB_NAME", "template_db"), // Unique database name
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		NatsURL:    getEnv("NATS_URL", "nats://localhost:4222"),
	}

	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func (c *Config) PostgresDSN() string {
	return "host=" + c.DBHost + " user=" + c.DBUser + " password=" + c.DBPassword + " dbname=" + c.DBName + " port=" + c.DBPort + " sslmode=" + c.DBSSLMode
}
