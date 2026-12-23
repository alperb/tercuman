package storage_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"

	"github.com/google/uuid"

	"github.com/alperb/tercuman/internal/storage"
)

var silentLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

func openTestDatabase(t *testing.T) *storage.Database {
	t.Helper()
	url := os.Getenv("TERCUMAN_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TERCUMAN_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	database, err := storage.Open(ctx, url, silentLogger)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx, silentLogger); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return database
}

func TestMigrationsAreNumberedAndOrdered(t *testing.T) {
	migrations, err := storage.Migrations()
	if err != nil {
		t.Fatalf("Migrations: %v", err)
	}
	for index, migration := range migrations {
		if migration.Version != index+1 {
			t.Errorf("migration %s has version %d, want %d", migration.Name, migration.Version, index+1)
		}
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	database := openTestDatabase(t)
	if err := database.Migrate(context.Background(), silentLogger); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
}

func TestInOrganizationRejectsMissingOrganizationID(t *testing.T) {
	database := openTestDatabase(t)
	err := database.InOrganization(context.Background(), uuid.Nil, func(*storage.Transaction) error { return nil })
	if err == nil {
		t.Fatal("InOrganization with uuid.Nil succeeded, want an error")
	}
}
