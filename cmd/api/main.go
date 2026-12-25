package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v3"

	"github.com/alperb/tercuman/internal/api"
	"github.com/alperb/tercuman/internal/configuration"
	"github.com/alperb/tercuman/internal/jobs"
	"github.com/alperb/tercuman/internal/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api exited", "error", err)
		os.Exit(1)
	}
}

func run() error {
	settings, err := configuration.Load()
	if err != nil {
		return err
	}
	logger := settings.Logger().With("service", "api")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	database, err := storage.Open(ctx, settings.DatabaseURL, logger)
	if err != nil {
		return err
	}
	defer database.Close()

	if settings.IsDatabaseAutoMigrationEnabled {
		if err := database.Migrate(ctx, logger, jobs.MigrationStep(database)); err != nil {
			return err
		}
	}

	jobClient, err := jobs.NewClientInsert(database, logger)
	if err != nil {
		return err
	}

	server := api.NewServer(database, jobClient, logger)
	logger.Info("api listening", "address", settings.APIAddress)
	// Listen returns once ctx is cancelled and in-flight requests have drained.
	return server.Application().Listen(settings.APIAddress, fiber.ListenConfig{
		GracefulContext:       ctx,
		ShutdownTimeout:       settings.ShutdownTimeout,
		DisableStartupMessage: true,
	})
}
