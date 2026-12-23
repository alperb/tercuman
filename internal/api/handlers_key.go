package api

import (
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"

	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/jobs"
	"github.com/alperb/tercuman/internal/storage"
)

func (server *Server) registerKeyRoutes() {
	server.application.Post("/v1/organizations/:organization/projects/:project/keys", server.handleKeyCreate)
	server.application.Get("/v1/organizations/:organization/projects/:project/keys", server.handleKeyList)
	server.application.Get("/v1/organizations/:organization/projects/:project/keys/:key/translations", server.handleTranslationList)
}

type requestKeyCreate struct {
	Namespace     string  `json:"namespace"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	MaximumLength *int    `json:"maximum_length"`
	SourceValue   *string `json:"source_value"`
}

func (server *Server) handleKeyCreate(fiberContext fiber.Ctx) error {
	organizationID, projectID, err := parseOrganizationAndProjectIDs(fiberContext)
	if err != nil {
		return err
	}
	var body requestKeyCreate
	if err := bindJSON(fiberContext, &body); err != nil {
		return err
	}
	if strings.TrimSpace(body.Name) == "" {
		return fmt.Errorf("%w: name is required", domain.ErrorValidation)
	}

	key := domain.Key{
		ID: domain.NewID(), ProjectID: projectID, Namespace: body.Namespace, Name: body.Name,
		Description: body.Description, MaximumLength: body.MaximumLength,
	}
	ctx := fiberContext.Context()
	err = server.database.InOrganization(ctx, organizationID, func(transaction *storage.Transaction) error {
		project, err := transaction.Projects().GetByID(ctx, projectID)
		if err != nil {
			return err
		}
		if err := transaction.Keys().Create(ctx, &key); err != nil {
			return err
		}
		if body.SourceValue != nil {
			if err := transaction.Translations().SetValue(ctx, key.ID, project.SourceLocale, *body.SourceValue,
				domain.TranslationStatusApproved, domain.TranslationProvenanceHuman, nil); err != nil {
				return err
			}
		}
		return jobs.Enqueue(ctx, server.jobClient, transaction,
			jobs.ArgumentsKeyCreated{OrganizationID: organizationID, KeyID: key.ID})
	})
	if err != nil {
		return err
	}
	return fiberContext.Status(fiber.StatusCreated).JSON(key)
}

func (server *Server) handleKeyList(fiberContext fiber.Ctx) error {
	organizationID, projectID, err := parseOrganizationAndProjectIDs(fiberContext)
	if err != nil {
		return err
	}
	ctx := fiberContext.Context()
	var keys []domain.Key
	err = server.database.InOrganization(ctx, organizationID, func(transaction *storage.Transaction) error {
		keys, err = transaction.Keys().ListByProjectID(ctx, projectID)
		return err
	})
	if err != nil {
		return err
	}
	return fiberContext.JSON(fiber.Map{"keys": keys})
}

func (server *Server) handleTranslationList(fiberContext fiber.Ctx) error {
	organizationID, projectID, err := parseOrganizationAndProjectIDs(fiberContext)
	if err != nil {
		return err
	}
	keyID, err := parsePathID(fiberContext, "key")
	if err != nil {
		return err
	}
	ctx := fiberContext.Context()
	var translations []domain.Translation
	err = server.database.InOrganization(ctx, organizationID, func(transaction *storage.Transaction) error {
		key, err := transaction.Keys().GetByID(ctx, keyID)
		if err != nil {
			return err
		}
		if key.ProjectID != projectID {
			return storage.ErrorNotFound
		}
		translations, err = transaction.Translations().ListByKeyID(ctx, keyID)
		return err
	})
	if err != nil {
		return err
	}
	return fiberContext.JSON(fiber.Map{"translations": translations})
}
