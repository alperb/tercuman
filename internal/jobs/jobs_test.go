package jobs_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/riverqueue/river"

	"github.com/alperb/tercuman/internal/daemon"
	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/jobs"
	"github.com/alperb/tercuman/internal/storage"
)

var silentLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestKeyCreatedJobCreatesMissingTranslations(t *testing.T) {
	url := os.Getenv("TERCUMAN_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TERCUMAN_TEST_DATABASE_URL is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	database, err := storage.Open(ctx, url, silentLogger)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()
	if err := database.Migrate(ctx, silentLogger, jobs.MigrationStep(database)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	insertClient, err := jobs.NewClientInsert(database, silentLogger)
	if err != nil {
		t.Fatalf("NewClientInsert: %v", err)
	}

	organization := domain.Organization{ID: domain.NewID(), Name: "Jobs"}
	organization.Slug = "jobs-" + organization.ID.String()[24:]
	project := domain.Project{ID: domain.NewID(), Slug: "app", Name: "App", SourceLocale: "en", TargetLocales: []string{"de", "tr"}}
	key := domain.Key{ID: domain.NewID(), ProjectID: project.ID, Name: "title"}
	err = database.InOrganization(ctx, organization.ID, func(transaction *storage.Transaction) error {
		if err := transaction.Organizations().Create(ctx, &organization); err != nil {
			return err
		}
		if err := transaction.Projects().Create(ctx, &project); err != nil {
			return err
		}
		if err := transaction.Keys().Create(ctx, &key); err != nil {
			return err
		}
		return jobs.Enqueue(ctx, insertClient, transaction, jobs.ArgumentsKeyCreated{OrganizationID: organization.ID, KeyID: key.ID})
	})
	if err != nil {
		t.Fatalf("seed and enqueue: %v", err)
	}

	worker, err := jobs.NewWorker(ctx, url, database, silentLogger, 2)
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	defer worker.Close()
	supervisor := daemon.NewSupervisor(silentLogger, 10*time.Second)
	supervisor.Add(jobs.Daemon("job-queue", worker.Client, 5*time.Second), daemon.Critical())
	workerContext, stopWorker := context.WithCancel(ctx)
	workerStopped := make(chan error, 1)
	go func() { workerStopped <- supervisor.Run(workerContext) }()
	defer func() {
		stopWorker()
		if err := <-workerStopped; err != nil {
			t.Errorf("worker supervisor: %v", err)
		}
	}()

	deadline := time.Now().Add(15 * time.Second)
	for {
		var translations []domain.Translation
		err := database.InOrganization(ctx, organization.ID, func(transaction *storage.Transaction) error {
			var err error
			translations, err = transaction.Translations().ListByKeyID(ctx, key.ID)
			return err
		})
		if err != nil {
			t.Fatalf("ListByKeyID: %v", err)
		}
		if len(translations) == 2 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("worker created %d translations, want 2", len(translations))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestEnqueueRolledBackWithTransaction(t *testing.T) {
	url := os.Getenv("TERCUMAN_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TERCUMAN_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	database, err := storage.Open(ctx, url, silentLogger)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()
	if err := database.Migrate(ctx, silentLogger, jobs.MigrationStep(database)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	insertClient, err := jobs.NewClientInsert(database, silentLogger)
	if err != nil {
		t.Fatalf("NewClientInsert: %v", err)
	}

	errorRollback := errors.New("roll back")
	organizationID := domain.NewID()
	arguments := jobs.ArgumentsKeyCreated{OrganizationID: organizationID, KeyID: domain.NewID()}
	err = database.InOrganization(ctx, organizationID, func(transaction *storage.Transaction) error {
		if err := jobs.Enqueue(ctx, insertClient, transaction, arguments); err != nil {
			return err
		}
		return errorRollback
	})
	if !errors.Is(err, errorRollback) {
		t.Fatalf("InOrganization = %v, want the rollback error", err)
	}

	result, err := insertClient.JobList(ctx, river.NewJobListParams().Kinds(arguments.Kind()).First(10_000))
	if err != nil {
		t.Fatalf("JobList: %v", err)
	}
	for _, job := range result.Jobs {
		var listed jobs.ArgumentsKeyCreated
		if err := json.Unmarshal(job.EncodedArgs, &listed); err == nil && listed.KeyID == arguments.KeyID {
			t.Fatalf("job %d survived the rollback", job.ID)
		}
	}
}
