package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alperb/tercuman/internal/configuration"
	"github.com/alperb/tercuman/internal/daemon"
	"github.com/alperb/tercuman/internal/jobs"
	"github.com/alperb/tercuman/internal/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker exited", "error", err)
		os.Exit(1)
	}
}

func run() error {
	settings, err := configuration.Load()
	if err != nil {
		return err
	}
	logger := settings.Logger().With("service", "worker")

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

	worker, err := jobs.NewWorker(ctx, settings.DatabaseURL, database, logger, settings.WorkerConcurrency)
	if err != nil {
		return err
	}
	defer worker.Close()

	supervisor := daemon.NewSupervisor(logger, settings.ShutdownTimeout)
	// The River client can't be restarted after it stops, so a failure ends the
	// process and the orchestrator restarts it.
	supervisor.Add(jobs.Daemon("job-queue", worker.Client, settings.ShutdownTimeout*2/3),
		daemon.WithRestartPolicy(daemon.RestartPolicyNever), daemon.Critical())
	supervisor.Add(daemon.HTTPServer("health", &http.Server{
		Addr:              settings.WorkerHealthAddress,
		Handler:           newHealthHandler(supervisor),
		ReadHeaderTimeout: 5 * time.Second,
	}, 5*time.Second), daemon.WithRestartLimit(5))

	logger.Info("worker started", "concurrency", settings.WorkerConcurrency, "health_address", settings.WorkerHealthAddress)
	return supervisor.Run(ctx)
}

func newHealthHandler(supervisor *daemon.Supervisor) http.Handler {
	router := http.NewServeMux()
	router.HandleFunc("GET /healthz", func(writer http.ResponseWriter, request *http.Request) {
		status := http.StatusOK
		if !supervisor.IsHealthy() {
			status = http.StatusServiceUnavailable
		}
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(status)
		_ = json.NewEncoder(writer).Encode(map[string]any{"daemons": supervisor.Statuses()})
	})
	return router
}
