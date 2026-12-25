package storage

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm/clause"

	"github.com/alperb/tercuman/internal/domain"
)

type modelTranslation struct {
	ID                uuid.UUID `gorm:"primaryKey"`
	OrganizationID    uuid.UUID
	KeyID             uuid.UUID
	Locale            string
	Status            domain.TranslationStatus
	CurrentRevisionID *uuid.UUID
	CurrentRevision   *modelTranslationRevision `gorm:"foreignKey:CurrentRevisionID"`
	UpdatedAt         time.Time
}

func (modelTranslation) TableName() string { return "translations" }

func (model modelTranslation) toDomain() domain.Translation {
	translation := domain.Translation{
		ID: model.ID, OrganizationID: model.OrganizationID, KeyID: model.KeyID,
		Locale: model.Locale, Status: model.Status, UpdatedAt: model.UpdatedAt,
	}
	if model.CurrentRevision != nil {
		translation.Value = &model.CurrentRevision.Value
		translation.Provenance = &model.CurrentRevision.Provenance
	}
	return translation
}

type modelTranslationRevision struct {
	ID             uuid.UUID `gorm:"primaryKey"`
	OrganizationID uuid.UUID
	TranslationID  uuid.UUID
	Value          string
	Provenance     domain.TranslationProvenance
	Author         *string
	CreatedAt      time.Time
}

func (modelTranslationRevision) TableName() string { return "translation_revisions" }

func (transaction *Transaction) Translations() RepositoryTranslation {
	return RepositoryTranslation{transaction: transaction}
}

type RepositoryTranslation struct{ transaction *Transaction }

// SetValue records value as a new revision and makes it the current one,
// creating the translation for (keyID, locale) if it doesn't exist yet.
func (repository RepositoryTranslation) SetValue(ctx context.Context, keyID uuid.UUID, locale, value string,
	status domain.TranslationStatus, provenance domain.TranslationProvenance, author *string) error {
	if err := errors.Join(status.Validate(), provenance.Validate()); err != nil {
		return err
	}
	database := repository.transaction.gorm.WithContext(ctx)
	organizationID := repository.transaction.organizationID

	candidate := modelTranslation{ID: domain.NewID(), OrganizationID: organizationID, KeyID: keyID, Locale: locale, Status: status}
	err := database.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key_id"}, {Name: "locale"}},
		DoUpdates: clause.AssignmentColumns([]string{"status", "updated_at"}),
	}).Create(&candidate).Error
	if err != nil {
		return translateError(err)
	}
	// On conflict the existing row keeps its own id, so the stored row is read
	// into a fresh struct: GORM would add candidate's generated id to the WHERE.
	var stored modelTranslation
	if err := database.Take(&stored, "key_id = ? AND locale = ?", keyID, locale).Error; err != nil {
		return translateError(err)
	}

	revision := modelTranslationRevision{
		ID: domain.NewID(), OrganizationID: organizationID, TranslationID: stored.ID,
		Value: value, Provenance: provenance, Author: author,
	}
	if err := database.Create(&revision).Error; err != nil {
		return translateError(err)
	}
	err = database.Model(&modelTranslation{}).Where("id = ?", stored.ID).
		Update("current_revision_id", revision.ID).Error
	return translateError(err)
}

// CreateMissingByKeyID adds a "missing" translation for every target locale of the
// key's project that has none yet, and returns how many it added.
func (repository RepositoryTranslation) CreateMissingByKeyID(ctx context.Context, keyID uuid.UUID) (int64, error) {
	database := repository.transaction.gorm.WithContext(ctx)

	var key modelKey
	if err := database.Select("project_id").Take(&key, "id = ?", keyID).Error; err != nil {
		return 0, translateError(err)
	}
	var targetLocales, existingLocales []string
	if err := database.Model(&modelProjectLocale{}).Where("project_id = ?", key.ProjectID).Pluck("locale", &targetLocales).Error; err != nil {
		return 0, translateError(err)
	}
	if err := database.Model(&modelTranslation{}).Where("key_id = ?", keyID).Pluck("locale", &existingLocales).Error; err != nil {
		return 0, translateError(err)
	}

	var missing []modelTranslation
	for _, locale := range targetLocales {
		if !slices.Contains(existingLocales, locale) {
			missing = append(missing, modelTranslation{
				ID: domain.NewID(), OrganizationID: repository.transaction.organizationID,
				KeyID: keyID, Locale: locale, Status: domain.TranslationStatusMissing,
			})
		}
	}
	if len(missing) == 0 {
		return 0, nil
	}
	result := database.Clauses(clause.OnConflict{DoNothing: true}).Create(&missing)
	return result.RowsAffected, translateError(result.Error)
}

func (repository RepositoryTranslation) ListByKeyID(ctx context.Context, keyID uuid.UUID) ([]domain.Translation, error) {
	var models []modelTranslation
	err := repository.transaction.gorm.WithContext(ctx).
		Preload("CurrentRevision").
		Where("key_id = ?", keyID).
		Order("locale").
		Find(&models).Error
	if err != nil {
		return nil, translateError(err)
	}
	translations := make([]domain.Translation, 0, len(models))
	for _, model := range models {
		translations = append(translations, model.toDomain())
	}
	return translations, nil
}
