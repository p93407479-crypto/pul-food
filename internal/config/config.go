// Package config loads and validates service configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

// Supported application environment names.
const (
	EnvLocal = "local"
	EnvProd  = "prod"

	defaultAppEnv   = EnvLocal
	defaultLogLevel = "info"
	defaultGRPCPort = 50051
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	AppEnv      string
	LogLevel    slog.Level
	GRPCPort    int
	DatabaseURL string
}

// Load reads and validates application configuration from environment variables.
func Load() (Config, error) {
	appEnv := strings.ToLower(getEnvOrDefault("APP_ENV", defaultAppEnv))
	if appEnv != EnvLocal && appEnv != EnvProd {
		return Config{}, fmt.Errorf("invalid APP_ENV %q: must be %q or %q", appEnv, EnvLocal, EnvProd)
	}

	logLevel, err := parseLogLevel(getEnvOrDefault("LOG_LEVEL", defaultLogLevel))
	if err != nil {
		return Config{}, err
	}

	grpcPort, err := parsePort(getEnvOrDefault("GRPC_PORT", strconv.Itoa(defaultGRPCPort)))
	if err != nil {
		return Config{}, fmt.Errorf("invalid GRPC_PORT: %w", err)
	}

	databaseURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	return Config{
		AppEnv:      appEnv,
		LogLevel:    logLevel,
		GRPCPort:    grpcPort,
		DatabaseURL: databaseURL,
	}, nil
}

// IsLocal reports whether the service is running in local development mode.
func (c Config) IsLocal() bool {
	return c.AppEnv == EnvLocal
}

// GRPCAddr returns the network address for the gRPC listener.
func (c Config) GRPCAddr() string {
	return fmt.Sprintf(":%d", c.GRPCPort)
}

func getEnvOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func parseLogLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(raw) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("invalid LOG_LEVEL %q: must be debug, info, warn, or error", raw)
	}
}

func parsePort(raw string) (int, error) {
	port, err := strconv.Atoi(raw)
	if err != nil {
		return 0, err
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("port %d out of range 1..65535", port)
	}
	return port, nil
}
