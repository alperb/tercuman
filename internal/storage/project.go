package storage

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/alperb/tercuman/internal/domain"
)

type modelProject struct {
	ID             uuid.UUID `gorm:"primaryKey"`
	OrganizationID uuid.UUID
	Slug           string
	Name           string
	SourceLocale   string
	CreatedAt      time.Time
	Locales        []modelProjectLocale `gorm:"foreignKey:ProjectID"`
}

func (modelProject) TableName() string { return "projects" }

func (model modelProject) toDomain() domain.Project {
	targetLocales := make([]string, 0, len(model.Locales))
	for _, locale := range model.Locales {
		targetLocales = append(targetLocales, locale.Locale)
	}
	return domain.Project{
		ID: model.ID, OrganizationID: model.OrganizationID, Slug: model.Slug, Name: model.Name,
		SourceLocale: model.SourceLocale, TargetLocales: targetLocales, CreatedAt: model.CreatedAt,
	}
}

type modelProjectLocale struct {
	OrganizationID uuid.UUID
	ProjectID      uuid.UUID `gorm:"primaryKey"`
	Locale         string    `gorm:"primaryKey"`
	CreatedAt      time.Time
}

func (modelProjectLocale) TableName() string { return "project_locales" }

func orderByLocale(database *gorm.DB) *gorm.DB { return database.Order("locale") }

func (transaction *Transaction) Projects() RepositoryProject {
	return RepositoryProject{transaction: transaction}
}

type RepositoryProject struct{ transaction *Transaction }

func (repository RepositoryProject) Create(ctx context.Context, project *domain.Project) error {
	if err := project.Validate(); err != nil {
		return err
	}
	model := modelProject{
		ID: project.ID, OrganizationID: repository.transaction.organizationID,
		Slug: project.Slug, Name: project.Name, SourceLocale: project.SourceLocale,
	}
	for _, locale := range project.TargetLocales {
		model.Locales = append(model.Locales, modelProjectLocale{OrganizationID: model.OrganizationID, Locale: locale})
	}
	if err := repository.transaction.gorm.WithContext(ctx).Create(&model).Error; err != nil {
		return translateError(err)
	}
	*project = model.toDomain()
	return nil
}

func (repository RepositoryProject) GetByID(ctx context.Context, projectID uuid.UUID) (domain.Project, error) {
	var model modelProject
	err := repository.transaction.gorm.WithContext(ctx).
		Preload("Locales", orderByLocale).
		Take(&model, "id = ?", projectID).Error
	return model.toDomain(), translateError(err)
}

func (repository RepositoryProject) List(ctx context.Context) ([]domain.Project, error) {
	var models []modelProject
	err := repository.transaction.gorm.WithContext(ctx).
		Preload("Locales", orderByLocale).
		Order("slug").
		Find(&models).Error
	if err != nil {
		return nil, translateError(err)
	}
	projects := make([]domain.Project, 0, len(models))
	for _, model := range models {
		projects = append(projects, model.toDomain())
	}
	return projects, nil
}
