// Package config loads runtime configuration from the environment.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all runtime configuration for the API server. Every value
// has a default so the service starts cleanly with no environment set,
// which keeps local development and container startup identical.
type Config struct {
	// Port the HTTP server listens on.
	Port string
	// LogLevel controls the minimum severity emitted by the logger
	// (debug, info, warn, error).
	LogLevel string
	// ReadHeaderTimeout bounds how long the server waits to read request
	// headers, mitigating slow-loris style connections.
	ReadHeaderTimeout time.Duration
	// ShutdownTimeout bounds how long the server waits for in-flight
	// requests to finish during a graceful shutdown.
	ShutdownTimeout time.Duration
}

// Load reads configuration from environment variables, falling back to
// production-sane defaults for anything unset.
func Load() (Config, error) {
	cfg := Config{
		Port:              getEnv("PORT", "8080"),
		LogLevel:          getEnv("LOG_LEVEL", "info"),
		ReadHeaderTimeout: 5 * time.Second,
		ShutdownTimeout:   10 * time.Second,
	}

	if v := os.Getenv("SHUTDOWN_TIMEOUT_SECONDS"); v != "" {
		seconds, err := strconv.Atoi(v)
		if err != nil {
			return Config{}, fmt.Errorf("parsing SHUTDOWN_TIMEOUT_SECONDS: %w", err)
		}
		cfg.ShutdownTimeout = time.Duration(seconds) * time.Second
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
