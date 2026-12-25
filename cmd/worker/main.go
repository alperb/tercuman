package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"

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

	signalContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithCancelCause(signalContext)
	defer cancel(nil)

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

	healthStopped := make(chan error, 1)
	go func() {
		err := newHealthApplication(supervisor).Listen(settings.WorkerHealthAddress, fiber.ListenConfig{
			GracefulContext:       ctx,
			ShutdownTimeout:       5 * time.Second,
			DisableStartupMessage: true,
		})
		// A health server that can't serve takes the worker down with it, so
		// the orchestrator never sees a worker it can't probe.
		if err != nil {
			cancel(err)
		}
		healthStopped <- err
	}()

	logger.Info("worker started", "concurrency", settings.WorkerConcurrency, "health_address", settings.WorkerHealthAddress)
	supervisorError := supervisor.Run(ctx)
	cancel(nil)
	return errors.Join(supervisorError, <-healthStopped)
}

func newHealthApplication(supervisor *daemon.Supervisor) *fiber.App {
	application := fiber.New()
	application.Get("/healthz", func(fiberContext fiber.Ctx) error {
		status := fiber.StatusOK
		if !supervisor.IsHealthy() {
			status = fiber.StatusServiceUnavailable
		}
		return fiberContext.Status(status).JSON(fiber.Map{"daemons": supervisor.Statuses()})
	})
	return application
}
