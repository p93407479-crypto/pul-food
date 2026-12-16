package config

import (
	"log/slog"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("GRPC_PORT", "")
	t.Setenv("DATABASE_URL", "postgres://pul:pul@localhost:5432/pul_food?sslmode=disable")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if !cfg.IsLocal() {
		t.Errorf("IsLocal() = false, want true")
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Errorf("LogLevel = %v, want %v", cfg.LogLevel, slog.LevelInfo)
	}
	if cfg.GRPCAddr() != ":50051" {
		t.Errorf("GRPCAddr() = %q, want %q", cfg.GRPCAddr(), ":50051")
	}
}

func TestLoadRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	if _, err := Load(); err == nil {
		t.Fatal("Load() expected error when DATABASE_URL is empty, got nil")
	}
}

func TestLoadValidationErrors(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
	}{
		{
			name: "invalid app env",
			env: map[string]string{
				"APP_ENV":      "staging",
				"DATABASE_URL": "postgres://localhost/db",
			},
		},
		{
			name: "invalid log level",
			env: map[string]string{
				"LOG_LEVEL":    "trace",
				"DATABASE_URL": "postgres://localhost/db",
			},
		},
		{
			name: "invalid grpc port",
			env: map[string]string{
				"GRPC_PORT":    "99999",
				"DATABASE_URL": "postgres://localhost/db",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("APP_ENV", "")
			t.Setenv("LOG_LEVEL", "")
			t.Setenv("GRPC_PORT", "")
			t.Setenv("DATABASE_URL", "")

			for k, v := range tc.env {
				t.Setenv(k, v)
			}

			if _, err := Load(); err == nil {
				t.Fatalf("Load() expected error for %s, got nil", tc.name)
			}
		})
	}
}
