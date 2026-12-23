package configuration

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Configuration struct {
	DatabaseURL                    string
	IsDatabaseAutoMigrationEnabled bool
	LogLevel                       slog.Level
	LogFormat                      string
	ShutdownTimeout                time.Duration

	APIAddress string

	WorkerHealthAddress string
	WorkerConcurrency   int
}

func Load() (Configuration, error) {
	configuration := Configuration{
		DatabaseURL:         os.Getenv("TERCUMAN_DATABASE_URL"),
		LogFormat:           readEnvironment("TERCUMAN_LOG_FORMAT", "json"),
		APIAddress:          readEnvironment("TERCUMAN_API_ADDRESS", ":8080"),
		WorkerHealthAddress: readEnvironment("TERCUMAN_WORKER_HEALTH_ADDRESS", ":9090"),
	}
	var err error
	if configuration.IsDatabaseAutoMigrationEnabled, err = strconv.ParseBool(readEnvironment("TERCUMAN_DATABASE_AUTO_MIGRATE", "true")); err != nil {
		return configuration, fmt.Errorf("TERCUMAN_DATABASE_AUTO_MIGRATE: %w", err)
	}
	if err = configuration.LogLevel.UnmarshalText([]byte(readEnvironment("TERCUMAN_LOG_LEVEL", "info"))); err != nil {
		return configuration, fmt.Errorf("TERCUMAN_LOG_LEVEL: %w", err)
	}
	if configuration.ShutdownTimeout, err = time.ParseDuration(readEnvironment("TERCUMAN_SHUTDOWN_TIMEOUT", "30s")); err != nil {
		return configuration, fmt.Errorf("TERCUMAN_SHUTDOWN_TIMEOUT: %w", err)
	}
	configuration.WorkerConcurrency, err = strconv.Atoi(readEnvironment("TERCUMAN_WORKER_CONCURRENCY", "10"))
	if err != nil || configuration.WorkerConcurrency < 1 {
		return configuration, fmt.Errorf("TERCUMAN_WORKER_CONCURRENCY: must be a positive integer")
	}
	if configuration.DatabaseURL == "" {
		return configuration, fmt.Errorf("TERCUMAN_DATABASE_URL is required")
	}
	if configuration.LogFormat != "json" && configuration.LogFormat != "text" {
		return configuration, fmt.Errorf("TERCUMAN_LOG_FORMAT: must be json or text")
	}
	return configuration, nil
}

func (configuration Configuration) Logger() *slog.Logger {
	options := &slog.HandlerOptions{Level: configuration.LogLevel}
	if configuration.LogFormat == "text" {
		return slog.New(slog.NewTextHandler(os.Stderr, options))
	}
	return slog.New(slog.NewJSONHandler(os.Stderr, options))
}

func readEnvironment(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
