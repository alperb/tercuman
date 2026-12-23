package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"github.com/alperb/tercuman/internal/daemon"
	"github.com/alperb/tercuman/internal/storage"
)

// Inserting uses database/sql so jobs can join GORM transactions; working
// needs River's pgx driver (LISTEN/NOTIFY), so the two use different clients.
type (
	ClientInsert = river.Client[*sql.Tx]
	ClientWorker = river.Client[pgx.Tx]
)

func NewClientInsert(database *storage.Database, logger *slog.Logger) (*ClientInsert, error) {
	connection, err := database.SQL()
	if err != nil {
		return nil, err
	}
	return river.NewClient(riverdatabasesql.New(connection), &river.Config{Logger: logger})
}

type Worker struct {
	Client *ClientWorker
	pool   *pgxpool.Pool
}

func (worker *Worker) Close() { worker.pool.Close() }

func NewWorker(ctx context.Context, databaseURL string, database *storage.Database, logger *slog.Logger, concurrency int) (*Worker, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("job queue pool: %w", err)
	}
	workers := river.NewWorkers()
	river.AddWorker(workers, &WorkerKeyCreated{database: database, logger: logger})

	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Logger:  logger,
		Workers: workers,
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: concurrency}},
	})
	if err != nil {
		pool.Close()
		return nil, err
	}
	return &Worker{Client: client, pool: pool}, nil
}

// Enqueue inserts the job in the caller's transaction, so the job exists if and
// only if the change that caused it commits.
func Enqueue(ctx context.Context, client *ClientInsert, transaction *storage.Transaction, arguments river.JobArgs) error {
	sqlTransaction, err := transaction.SQL()
	if err != nil {
		return err
	}
	if _, err := client.InsertTx(ctx, sqlTransaction, arguments, nil); err != nil {
		return fmt.Errorf("enqueue %s: %w", arguments.Kind(), err)
	}
	return nil
}

func MigrationStep(database *storage.Database) func(context.Context) error {
	return func(ctx context.Context) error {
		connection, err := database.SQL()
		if err != nil {
			return err
		}
		migrator, err := rivermigrate.New(riverdatabasesql.New(connection), nil)
		if err != nil {
			return err
		}
		if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
			return fmt.Errorf("job queue migrations: %w", err)
		}
		return nil
	}
}

// Daemon runs the queue consumer until shutdown, then lets running jobs finish
// for up to stopTimeout before cancelling them.
func Daemon(name string, client *ClientWorker, stopTimeout time.Duration) daemon.Daemon {
	return daemon.FromFunction(name, func(ctx context.Context) error {
		// Cancelling the context given to Start makes River cancel running jobs
		// at once, so it gets a context that shutdown doesn't cancel and Stop
		// below does the graceful part.
		if err := client.Start(context.WithoutCancel(ctx)); err != nil {
			return err
		}

		select {
		case <-ctx.Done():
		case <-client.Stopped():
			return errors.New("job queue client stopped unexpectedly")
		}

		stopContext, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopTimeout)
		defer cancel()
		if err := client.Stop(stopContext); err != nil {
			forceContext, forceCancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer forceCancel()
			return errors.Join(err, client.StopAndCancel(forceContext))
		}
		return nil
	})
}
