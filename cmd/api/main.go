package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alperb/tercuman/internal/api"
	"github.com/alperb/tercuman/internal/configuration"
	"github.com/alperb/tercuman/internal/daemon"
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

	server := &http.Server{
		Addr:              settings.APIAddress,
		Handler:           api.NewServer(database, jobClient, logger).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	supervisor := daemon.NewSupervisor(logger, settings.ShutdownTimeout)
	supervisor.Add(daemon.HTTPServer("http", server, settings.ShutdownTimeout/2), daemon.WithRestartLimit(5), daemon.Critical())
	logger.Info("api listening", "address", settings.APIAddress)
	return supervisor.Run(ctx)
}
