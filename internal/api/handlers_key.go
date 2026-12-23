package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/jobs"
	"github.com/alperb/tercuman/internal/storage"
)

func (server *Server) registerKeyRoutes(router *http.ServeMux) {
	router.HandleFunc("POST /v1/organizations/{organization}/projects/{project}/keys", server.handleKeyCreate)
	router.HandleFunc("GET /v1/organizations/{organization}/projects/{project}/keys", server.handleKeyList)
	router.HandleFunc("GET /v1/organizations/{organization}/projects/{project}/keys/{key}/translations", server.handleTranslationList)
}

type requestKeyCreate struct {
	Namespace     string  `json:"namespace"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	MaximumLength *int    `json:"maximum_length"`
	SourceValue   *string `json:"source_value"`
}

func (server *Server) handleKeyCreate(writer http.ResponseWriter, request *http.Request) {
	organizationID, projectID, err := parseOrganizationAndProjectIDs(request)
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	var body requestKeyCreate
	if err := decodeJSON(request, &body); err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	if strings.TrimSpace(body.Name) == "" {
		server.writeStorageError(writer, request, fmt.Errorf("%w: name is required", domain.ErrorValidation))
		return
	}

	key := domain.Key{
		ID: domain.NewID(), ProjectID: projectID, Namespace: body.Namespace, Name: body.Name,
		Description: body.Description, MaximumLength: body.MaximumLength,
	}
	ctx := request.Context()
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
		server.writeStorageError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusCreated, key)
}

func (server *Server) handleKeyList(writer http.ResponseWriter, request *http.Request) {
	organizationID, projectID, err := parseOrganizationAndProjectIDs(request)
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	var keys []domain.Key
	err = server.database.InOrganization(request.Context(), organizationID, func(transaction *storage.Transaction) error {
		keys, err = transaction.Keys().ListByProjectID(request.Context(), projectID)
		return err
	})
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"keys": keys})
}

func (server *Server) handleTranslationList(writer http.ResponseWriter, request *http.Request) {
	organizationID, projectID, err := parseOrganizationAndProjectIDs(request)
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	keyID, err := parsePathID(request, "key")
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	var translations []domain.Translation
	err = server.database.InOrganization(request.Context(), organizationID, func(transaction *storage.Transaction) error {
		key, err := transaction.Keys().GetByID(request.Context(), keyID)
		if err != nil {
			return err
		}
		if key.ProjectID != projectID {
			return storage.ErrorNotFound
		}
		translations, err = transaction.Translations().ListByKeyID(request.Context(), keyID)
		return err
	})
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"translations": translations})
}
