package storage_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/storage"
)

func createTestOrganization(t *testing.T, database *storage.Database) domain.Organization {
	t.Helper()
	organization := domain.Organization{ID: domain.NewID(), Name: "Test"}
	organization.Slug = "test-" + organization.ID.String()[24:]
	err := database.InOrganization(context.Background(), organization.ID, func(transaction *storage.Transaction) error {
		return transaction.Organizations().Create(context.Background(), &organization)
	})
	if err != nil {
		t.Fatalf("create organization: %v", err)
	}
	return organization
}

func createTestProject(t *testing.T, database *storage.Database, organizationID uuid.UUID, targetLocales ...string) domain.Project {
	t.Helper()
	project := domain.Project{ID: domain.NewID(), Slug: "app", Name: "App", SourceLocale: "en", TargetLocales: targetLocales}
	err := database.InOrganization(context.Background(), organizationID, func(transaction *storage.Transaction) error {
		return transaction.Projects().Create(context.Background(), &project)
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	return project
}

func TestProjectCreateAndGetByID(t *testing.T) {
	database := openTestDatabase(t)
	ctx := context.Background()
	organization := createTestOrganization(t, database)
	project := createTestProject(t, database, organization.ID, "tr", "de")

	err := database.InOrganization(ctx, organization.ID, func(transaction *storage.Transaction) error {
		stored, err := transaction.Projects().GetByID(ctx, project.ID)
		if err != nil {
			return err
		}
		if stored.OrganizationID != organization.ID || stored.SourceLocale != "en" {
			t.Errorf("stored project = %+v", stored)
		}
		if len(stored.TargetLocales) != 2 || stored.TargetLocales[0] != "de" || stored.TargetLocales[1] != "tr" {
			t.Errorf("target locales = %v, want [de tr]", stored.TargetLocales)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("InOrganization: %v", err)
	}
}

func TestRowLevelSecurityIsolatesOrganizations(t *testing.T) {
	database := openTestDatabase(t)
	ctx := context.Background()
	owner := createTestOrganization(t, database)
	stranger := createTestOrganization(t, database)
	project := createTestProject(t, database, owner.ID, "tr")

	err := database.InOrganization(ctx, stranger.ID, func(transaction *storage.Transaction) error {
		projects, err := transaction.Projects().List(ctx)
		if err != nil {
			return err
		}
		if len(projects) != 0 {
			t.Errorf("stranger sees %d projects, want 0", len(projects))
		}
		if _, err := transaction.Projects().GetByID(ctx, project.ID); !errors.Is(err, storage.ErrorNotFound) {
			t.Errorf("stranger GetByID = %v, want ErrorNotFound", err)
		}
		if _, err := transaction.Organizations().Get(ctx); err != nil {
			t.Errorf("stranger can't read its own organization: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("InOrganization: %v", err)
	}
}

func TestProjectSlugConflict(t *testing.T) {
	database := openTestDatabase(t)
	organization := createTestOrganization(t, database)
	createTestProject(t, database, organization.ID)

	duplicate := domain.Project{ID: domain.NewID(), Slug: "app", Name: "App again", SourceLocale: "en"}
	err := database.InOrganization(context.Background(), organization.ID, func(transaction *storage.Transaction) error {
		return transaction.Projects().Create(context.Background(), &duplicate)
	})
	if !errors.Is(err, storage.ErrorConflict) {
		t.Fatalf("duplicate slug = %v, want ErrorConflict", err)
	}
}

func TestRepositoriesRejectInvalidValuesBeforeWriting(t *testing.T) {
	database := openTestDatabase(t)
	ctx := context.Background()

	organizationID := domain.NewID()
	invalidOrganization := domain.Organization{ID: organizationID, Slug: "Not Valid", Name: "Acme"}
	err := database.InOrganization(ctx, organizationID, func(transaction *storage.Transaction) error {
		return transaction.Organizations().Create(ctx, &invalidOrganization)
	})
	if !errors.Is(err, domain.ErrorValidation) {
		t.Fatalf("invalid organization = %v, want ErrorValidation", err)
	}

	organization := createTestOrganization(t, database)
	invalidProject := domain.Project{ID: domain.NewID(), Slug: "web", Name: "Web", SourceLocale: "en", TargetLocales: []string{"en"}}
	err = database.InOrganization(ctx, organization.ID, func(transaction *storage.Transaction) error {
		return transaction.Projects().Create(ctx, &invalidProject)
	})
	if !errors.Is(err, domain.ErrorValidation) {
		t.Fatalf("invalid project = %v, want ErrorValidation", err)
	}
}
