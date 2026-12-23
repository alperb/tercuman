package api

import (
	"github.com/gofiber/fiber/v3"

	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/storage"
)

func (server *Server) registerOrganizationRoutes() {
	server.application.Post("/v1/organizations", server.handleOrganizationCreate)
	server.application.Get("/v1/organizations/:organization", server.handleOrganizationGet)
}

type requestOrganizationCreate struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func (server *Server) handleOrganizationCreate(fiberContext fiber.Ctx) error {
	var body requestOrganizationCreate
	if err := bindJSON(fiberContext, &body); err != nil {
		return err
	}
	if err := findFirstError(domain.ValidateSlug(body.Slug), domain.ValidateName(body.Name)); err != nil {
		return err
	}

	ctx := fiberContext.Context()
	organization := domain.Organization{ID: domain.NewID(), Slug: body.Slug, Name: body.Name}
	err := server.database.InOrganization(ctx, organization.ID, func(transaction *storage.Transaction) error {
		return transaction.Organizations().Create(ctx, &organization)
	})
	if err != nil {
		return err
	}
	return fiberContext.Status(fiber.StatusCreated).JSON(organization)
}

func (server *Server) handleOrganizationGet(fiberContext fiber.Ctx) error {
	organizationID, err := parsePathID(fiberContext, "organization")
	if err != nil {
		return err
	}
	ctx := fiberContext.Context()
	var organization domain.Organization
	err = server.database.InOrganization(ctx, organizationID, func(transaction *storage.Transaction) error {
		organization, err = transaction.Organizations().Get(ctx)
		return err
	})
	if err != nil {
		return err
	}
	return fiberContext.JSON(organization)
}

func findFirstError(candidates ...error) error {
	for _, err := range candidates {
		if err != nil {
			return err
		}
	}
	return nil
}
