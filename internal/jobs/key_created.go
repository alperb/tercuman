package jobs

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"github.com/alperb/tercuman/internal/storage"
)

type ArgumentsKeyCreated struct {
	OrganizationID uuid.UUID `json:"organization_id"`
	KeyID          uuid.UUID `json:"key_id"`
}

func (ArgumentsKeyCreated) Kind() string { return "key.created" }

// WorkerKeyCreated gives a new key a "missing" translation in every target
// locale; the translation pipeline (ADR 0017) will pick those up from there.
type WorkerKeyCreated struct {
	river.WorkerDefaults[ArgumentsKeyCreated]
	database *storage.Database
	logger   *slog.Logger
}

func (worker *WorkerKeyCreated) Work(ctx context.Context, job *river.Job[ArgumentsKeyCreated]) error {
	return worker.database.InOrganization(ctx, job.Args.OrganizationID, func(transaction *storage.Transaction) error {
		createdCount, err := transaction.Translations().CreateMissingByKeyID(ctx, job.Args.KeyID)
		if err != nil {
			return err
		}
		worker.logger.Info("created missing translations", "key_id", job.Args.KeyID, "count", createdCount)
		return nil
	})
}
