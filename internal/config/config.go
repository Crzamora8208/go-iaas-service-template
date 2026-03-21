package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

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
	GRPCAddr       string
	DBHost         string
	DBPort         string
	DBName         string
	DBUser         string
	DBPassword     string
	DBSSLMode      string
	NatsURL        string
	NatsQueueGroup string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		GRPCAddr:       getEnv("GRPC_ADDR", "0.0.0.0:50199"), // Placeholder dummy port
		DBHost:         getEnv("DB_HOST", "localhost"),
		DBPort:         getEnv("DB_PORT", "5432"),
		DBName:         getEnv("DB_NAME", "template_db"), // Unique database name
		DBUser:         getEnv("DB_USER", "postgres"),
		DBPassword:     getEnv("DB_PASSWORD", ""),
		DBSSLMode:      getEnv("DB_SSLMODE", "disable"),
		NatsURL:        getEnv("NATS_URL", "nats://localhost:4222"),
		NatsQueueGroup: getEnv("NATS_QUEUE_GROUP", "workers"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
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

func (c *Config) Validate() error {
	var issues []string

	requiredEnvVars := []string{
		"GRPC_ADDR",
		"DB_HOST",
		"DB_PORT",
		"DB_NAME",
		"DB_USER",
		"DB_PASSWORD",
		"DB_SSLMODE",
	}
	for _, key := range requiredEnvVars {
		if _, ok := os.LookupEnv(key); !ok {
			issues = append(issues, fmt.Sprintf("%s must be set", key))
		}
	}

	if strings.TrimSpace(c.GRPCAddr) == "" {
		issues = append(issues, "GRPC_ADDR is required")
	} else {
		host, port, err := net.SplitHostPort(c.GRPCAddr)
		if err != nil {
			issues = append(issues, "GRPC_ADDR must be in host:port format")
		} else {
			if strings.TrimSpace(host) == "" {
				issues = append(issues, "GRPC_ADDR host cannot be empty")
			}
			p, err := strconv.Atoi(port)
			if err != nil || p < 1 || p > 65535 {
				issues = append(issues, "GRPC_ADDR port must be between 1 and 65535")
			}
		}
	}

	if strings.TrimSpace(c.DBHost) == "" {
		issues = append(issues, "DB_HOST is required")
	}
	if strings.TrimSpace(c.DBName) == "" {
		issues = append(issues, "DB_NAME is required")
	}
	if strings.TrimSpace(c.DBUser) == "" {
		issues = append(issues, "DB_USER is required")
	}
	if strings.TrimSpace(c.DBPassword) == "" {
		issues = append(issues, "DB_PASSWORD is required")
	}
	if strings.TrimSpace(c.DBPort) == "" {
		issues = append(issues, "DB_PORT is required")
	} else {
		p, err := strconv.Atoi(c.DBPort)
		if err != nil || p < 1 || p > 65535 {
			issues = append(issues, "DB_PORT must be a valid port between 1 and 65535")
		}
	}

	validDBSSLModes := map[string]struct{}{
		"disable":     {},
		"allow":       {},
		"prefer":      {},
		"require":     {},
		"verify-ca":   {},
		"verify-full": {},
	}
	if _, ok := validDBSSLModes[strings.TrimSpace(c.DBSSLMode)]; !ok {
		issues = append(issues, "DB_SSLMODE must be one of disable, allow, prefer, require, verify-ca, verify-full")
	}

	if strings.TrimSpace(c.NatsURL) != "" {
		u, err := url.Parse(c.NatsURL)
		if err != nil || strings.TrimSpace(u.Scheme) == "" || strings.TrimSpace(u.Host) == "" {
			issues = append(issues, "NATS_URL must be a valid URL")
		}
	}

	if strings.TrimSpace(c.NatsQueueGroup) == "" {
		issues = append(issues, "NATS_QUEUE_GROUP is required")
	}

	if len(issues) > 0 {
		return fmt.Errorf("invalid configuration: %s", strings.Join(issues, "; "))
	}

	return nil
}
