package api

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/google/uuid"

	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/storage"
)

func (server *Server) registerProjectRoutes(router *http.ServeMux) {
	router.HandleFunc("POST /v1/organizations/{organization}/projects", server.handleProjectCreate)
	router.HandleFunc("GET /v1/organizations/{organization}/projects", server.handleProjectList)
	router.HandleFunc("GET /v1/organizations/{organization}/projects/{project}", server.handleProjectGet)
}

type requestProjectCreate struct {
	Slug          string   `json:"slug"`
	Name          string   `json:"name"`
	SourceLocale  string   `json:"source_locale"`
	TargetLocales []string `json:"target_locales"`
}

func (server *Server) handleProjectCreate(writer http.ResponseWriter, request *http.Request) {
	organizationID, err := parsePathID(request, "organization")
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	var body requestProjectCreate
	if err := decodeJSON(request, &body); err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	project, err := buildProject(body)
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}

	err = server.database.InOrganization(request.Context(), organizationID, func(transaction *storage.Transaction) error {
		return transaction.Projects().Create(request.Context(), &project)
	})
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusCreated, project)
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

func (server *Server) handleProjectList(writer http.ResponseWriter, request *http.Request) {
	organizationID, err := parsePathID(request, "organization")
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	var projects []domain.Project
	err = server.database.InOrganization(request.Context(), organizationID, func(transaction *storage.Transaction) error {
		projects, err = transaction.Projects().List(request.Context())
		return err
	})
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"projects": projects})
}

func (server *Server) handleProjectGet(writer http.ResponseWriter, request *http.Request) {
	organizationID, projectID, err := parseOrganizationAndProjectIDs(request)
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	var project domain.Project
	err = server.database.InOrganization(request.Context(), organizationID, func(transaction *storage.Transaction) error {
		project, err = transaction.Projects().GetByID(request.Context(), projectID)
		return err
	})
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, project)
}

func parseOrganizationAndProjectIDs(request *http.Request) (organizationID, projectID uuid.UUID, err error) {
	if organizationID, err = parsePathID(request, "organization"); err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	projectID, err = parsePathID(request, "project")
	return organizationID, projectID, err
}
