package storage

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/alperb/tercuman/internal/domain"
)

type modelOrganization struct {
	ID        uuid.UUID `gorm:"primaryKey"`
	Slug      string
	Name      string
	CreatedAt time.Time
}

func (modelOrganization) TableName() string { return "organizations" }

func (model modelOrganization) toDomain() domain.Organization {
	return domain.Organization{ID: model.ID, Slug: model.Slug, Name: model.Name, CreatedAt: model.CreatedAt}
}

func (transaction *Transaction) Organizations() RepositoryOrganization {
	return RepositoryOrganization{transaction: transaction}
}

type RepositoryOrganization struct{ transaction *Transaction }

func (repository RepositoryOrganization) Create(ctx context.Context, organization *domain.Organization) error {
	if err := organization.Validate(); err != nil {
		return err
	}
	model := modelOrganization{ID: organization.ID, Slug: organization.Slug, Name: organization.Name}
	if err := repository.transaction.gorm.WithContext(ctx).Create(&model).Error; err != nil {
		return translateError(err)
	}
	*organization = model.toDomain()
	return nil
}

func (repository RepositoryOrganization) Get(ctx context.Context) (domain.Organization, error) {
	var model modelOrganization
	err := repository.transaction.gorm.WithContext(ctx).
		Take(&model, "id = ?", repository.transaction.organizationID).Error
	return model.toDomain(), translateError(err)
}
