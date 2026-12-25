package api

import (
	"fmt"
	"slices"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/storage"
)

func (server *Server) registerProjectRoutes() {
	server.application.Post("/v1/organizations/:organization/projects", server.handleProjectCreate)
	server.application.Get("/v1/organizations/:organization/projects", server.handleProjectList)
	server.application.Get("/v1/organizations/:organization/projects/:project", server.handleProjectGet)
}

type requestProjectCreate struct {
	Slug          string   `json:"slug"`
	Name          string   `json:"name"`
	SourceLocale  string   `json:"source_locale"`
	TargetLocales []string `json:"target_locales"`
}

func (server *Server) handleProjectCreate(fiberContext fiber.Ctx) error {
	organizationID, err := parsePathID(fiberContext, "organization")
	if err != nil {
		return err
	}
	var body requestProjectCreate
	if err := bindJSON(fiberContext, &body); err != nil {
		return err
	}
	project, err := buildProject(body)
	if err != nil {
		return err
	}

	ctx := fiberContext.Context()
	err = server.database.InOrganization(ctx, organizationID, func(transaction *storage.Transaction) error {
		return transaction.Projects().Create(ctx, &project)
	})
	if err != nil {
		return err
	}
	return fiberContext.Status(fiber.StatusCreated).JSON(project)
}

func buildProject(body requestProjectCreate) (domain.Project, error) {
	if err := findFirstError(domain.ValidateSlug(body.Slug), domain.ValidateName(body.Name)); err != nil {
		return domain.Project{}, err
	}
	sourceLocale, err := domain.NormalizeLocale(body.SourceLocale)
	if err != nil {
		return domain.Project{}, err
	}
	targetLocales := []string{}
	for _, locale := range body.TargetLocales {
		targetLocale, err := domain.NormalizeLocale(locale)
		if err != nil {
			return domain.Project{}, err
		}
		if targetLocale == sourceLocale {
			return domain.Project{}, fmt.Errorf("%w: target locale %s is the source locale", domain.ErrorValidation, targetLocale)
		}
		if !slices.Contains(targetLocales, targetLocale) {
			targetLocales = append(targetLocales, targetLocale)
		}
	}
	return domain.Project{
		ID: domain.NewID(), Slug: body.Slug, Name: body.Name,
		SourceLocale: sourceLocale, TargetLocales: targetLocales,
	}, nil
}

func (server *Server) handleProjectList(fiberContext fiber.Ctx) error {
	organizationID, err := parsePathID(fiberContext, "organization")
	if err != nil {
		return err
	}
	ctx := fiberContext.Context()
	var projects []domain.Project
	err = server.database.InOrganization(ctx, organizationID, func(transaction *storage.Transaction) error {
		projects, err = transaction.Projects().List(ctx)
		return err
	})
	if err != nil {
		return err
	}
	return fiberContext.JSON(fiber.Map{"projects": projects})
}

func (server *Server) handleProjectGet(fiberContext fiber.Ctx) error {
	organizationID, projectID, err := parseOrganizationAndProjectIDs(fiberContext)
	if err != nil {
		return err
	}
	ctx := fiberContext.Context()
	var project domain.Project
	err = server.database.InOrganization(ctx, organizationID, func(transaction *storage.Transaction) error {
		project, err = transaction.Projects().GetByID(ctx, projectID)
		return err
	})
	if err != nil {
		return err
	}
	return fiberContext.JSON(project)
}

func parseOrganizationAndProjectIDs(fiberContext fiber.Ctx) (organizationID, projectID uuid.UUID, err error) {
	if organizationID, err = parsePathID(fiberContext, "organization"); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	projectID, err = parsePathID(fiberContext, "project")
	return organizationID, projectID, err
}
