package storage

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/alperb/tercuman/internal/domain"
)

type modelKey struct {
	ID             uuid.UUID `gorm:"primaryKey"`
	OrganizationID uuid.UUID
	ProjectID      uuid.UUID
	Namespace      string
	Name           string
	Description    string
	MaximumLength  *int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (modelKey) TableName() string { return "keys" }

func modelKeyFromDomain(key domain.Key) modelKey {
	return modelKey{
		ID: key.ID, OrganizationID: key.OrganizationID, ProjectID: key.ProjectID, Namespace: key.Namespace,
		Name: key.Name, Description: key.Description, MaximumLength: key.MaximumLength,
	}
}

func (model modelKey) toDomain() domain.Key {
	return domain.Key{
		ID: model.ID, OrganizationID: model.OrganizationID, ProjectID: model.ProjectID, Namespace: model.Namespace,
		Name: model.Name, Description: model.Description, MaximumLength: model.MaximumLength,
		CreatedAt: model.CreatedAt, UpdatedAt: model.UpdatedAt,
	}
}

func (transaction *Transaction) Keys() RepositoryKey {
	return RepositoryKey{transaction: transaction}
}

type RepositoryKey struct{ transaction *Transaction }

func (repository RepositoryKey) Create(ctx context.Context, key *domain.Key) error {
	if err := key.Validate(); err != nil {
		return err
	}
	key.OrganizationID = repository.transaction.organizationID
	model := modelKeyFromDomain(*key)
	if err := repository.transaction.gorm.WithContext(ctx).Create(&model).Error; err != nil {
		return translateError(err)
	}
	*key = model.toDomain()
	return nil
}

func (repository RepositoryKey) GetByID(ctx context.Context, keyID uuid.UUID) (domain.Key, error) {
	var model modelKey
	err := repository.transaction.gorm.WithContext(ctx).Take(&model, "id = ?", keyID).Error
	return model.toDomain(), translateError(err)
}

func (repository RepositoryKey) ListByProjectID(ctx context.Context, projectID uuid.UUID) ([]domain.Key, error) {
	var models []modelKey
	err := repository.transaction.gorm.WithContext(ctx).
		Where("project_id = ?", projectID).
		Order("namespace").Order("name").
		Find(&models).Error
	if err != nil {
		return nil, translateError(err)
	}
	keys := make([]domain.Key, 0, len(models))
	for _, model := range models {
		keys = append(keys, model.toDomain())
	}
	return keys, nil
}
