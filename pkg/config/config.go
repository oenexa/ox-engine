package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// BaseConfig defines standardized configuration across all OX services.
type BaseConfig struct {
	ServiceName string
	Environment string
	HTTPPort    int
	GRPCPort    int
	LogLevel    string
	PostgresDSN string
	RedisAddr   string
}

// Load reads standardized environment variables with safe defaults.
func Load(serviceName string) (*BaseConfig, error) {
	if strings.TrimSpace(serviceName) == "" {
		return nil, fmt.Errorf("serviceName is required")
	}
	httpPort, err := parsePort("OX_HTTP_PORT", 8080)
	if err != nil {
		return nil, err
	}
	grpcPort, err := parsePort("OX_GRPC_PORT", 9090)
	if err != nil {
		return nil, err
	}
	cfg := &BaseConfig{
		ServiceName: serviceName,
		Environment: getEnv("OX_ENV", "production"),
		HTTPPort:    httpPort,
		GRPCPort:    grpcPort,
		LogLevel:    strings.ToLower(getEnv("OX_LOG_LEVEL", "info")),
		PostgresDSN: getEnv("OX_POSTGRES_DSN", "postgres://ox:ox@127.0.0.1:5432/ox_platform?sslmode=disable"),
		RedisAddr:   getEnv("OX_REDIS_ADDR", "127.0.0.1:6379"),
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate enforces configuration invariants.
func (c *BaseConfig) Validate() error {
	if c.HTTPPort <= 0 || c.HTTPPort > 65535 {
		return fmt.Errorf("invalid HTTPPort: %d", c.HTTPPort)
	}
	if c.GRPCPort <= 0 || c.GRPCPort > 65535 {
		return fmt.Errorf("invalid GRPCPort: %d", c.GRPCPort)
	}
	if c.HTTPPort == c.GRPCPort {
		return fmt.Errorf("HTTPPort and GRPCPort must not collide: %d", c.HTTPPort)
	}
	return nil
}

func parsePort(key string, fallback int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	p, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid integer for %s: %w", key, err)
	}
	return p, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
