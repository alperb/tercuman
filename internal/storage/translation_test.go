package storage_test

import (
	"context"
	"errors"
	"testing"

	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/storage"
)

func TestKeyCreateIsRejectedInOtherOrganizationsProject(t *testing.T) {
	database := openTestDatabase(t)
	owner := createTestOrganization(t, database)
	stranger := createTestOrganization(t, database)
	project := createTestProject(t, database, owner.ID)

	err := database.InOrganization(context.Background(), stranger.ID, func(transaction *storage.Transaction) error {
		key := domain.Key{ID: domain.NewID(), ProjectID: project.ID, Name: "smuggled"}
		return transaction.Keys().Create(context.Background(), &key)
	})
	if !errors.Is(err, storage.ErrorInvalid) {
		t.Fatalf("creating a key in another organization's project = %v, want ErrorInvalid", err)
	}
}

func TestTranslationsLifecycle(t *testing.T) {
	database := openTestDatabase(t)
	ctx := context.Background()
	organization := createTestOrganization(t, database)
	project := createTestProject(t, database, organization.ID, "de", "tr")

	err := database.InOrganization(ctx, organization.ID, func(transaction *storage.Transaction) error {
		key := domain.Key{ID: domain.NewID(), ProjectID: project.ID, Namespace: "home", Name: "title"}
		if err := transaction.Keys().Create(ctx, &key); err != nil {
			return err
		}
		keys, err := transaction.Keys().ListByProjectID(ctx, project.ID)
		if err != nil || len(keys) != 1 || keys[0].ID != key.ID {
			t.Errorf("ListByProjectID = %v, %v; want the created key", keys, err)
		}

		repository := transaction.Translations()
		if err := repository.SetValue(ctx, key.ID, "en", "Welcome", domain.TranslationStatusApproved, domain.TranslationProvenanceHuman, nil); err != nil {
			return err
		}
		if err := repository.SetValue(ctx, key.ID, "en", "Welcome!", domain.TranslationStatusApproved, domain.TranslationProvenanceHuman, nil); err != nil {
			return err
		}

		createdCount, err := repository.CreateMissingByKeyID(ctx, key.ID)
		if err != nil {
			return err
		}
		if createdCount != 2 {
			t.Errorf("CreateMissingByKeyID created %d, want 2", createdCount)
		}
		if createdCount, _ = repository.CreateMissingByKeyID(ctx, key.ID); createdCount != 0 {
			t.Errorf("second CreateMissingByKeyID created %d, want 0", createdCount)
		}

		translations, err := repository.ListByKeyID(ctx, key.ID)
		if err != nil {
			return err
		}
		if len(translations) != 3 {
			t.Fatalf("got %d translations, want 3", len(translations))
		}
		source := translations[1] // ordered by locale: de, en, tr
		if source.Locale != "en" || source.Value == nil || *source.Value != "Welcome!" {
			t.Errorf("source translation = %+v, want the latest revision \"Welcome!\"", source)
		}
		if translations[0].Status != domain.TranslationStatusMissing || translations[0].Value != nil {
			t.Errorf("de translation = %+v, want missing with no value", translations[0])
		}
		return nil
	})
	if err != nil {
		t.Fatalf("InOrganization: %v", err)
	}
}

func TestKeyAndTranslationRepositoriesRejectInvalidValues(t *testing.T) {
	database := openTestDatabase(t)
	ctx := context.Background()
	organization := createTestOrganization(t, database)
	project := createTestProject(t, database, organization.ID)

	invalidKey := domain.Key{ID: domain.NewID(), ProjectID: project.ID, Name: ""}
	err := database.InOrganization(ctx, organization.ID, func(transaction *storage.Transaction) error {
		return transaction.Keys().Create(ctx, &invalidKey)
	})
	if !errors.Is(err, domain.ErrorValidation) {
		t.Fatalf("invalid key = %v, want ErrorValidation", err)
	}

	err = database.InOrganization(ctx, organization.ID, func(transaction *storage.Transaction) error {
		key := domain.Key{ID: domain.NewID(), ProjectID: project.ID, Name: "title"}
		if err := transaction.Keys().Create(ctx, &key); err != nil {
			return err
		}
		return transaction.Translations().SetValue(ctx, key.ID, "en", "Welcome",
			domain.TranslationStatus("done"), domain.TranslationProvenanceHuman, nil)
	})
	if !errors.Is(err, domain.ErrorValidation) {
		t.Fatalf("unknown translation status = %v, want ErrorValidation", err)
	}
}
