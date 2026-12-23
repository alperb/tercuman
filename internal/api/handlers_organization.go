package api

import (
	"net/http"

	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/storage"
)

func (server *Server) registerOrganizationRoutes(router *http.ServeMux) {
	router.HandleFunc("POST /v1/organizations", server.handleOrganizationCreate)
	router.HandleFunc("GET /v1/organizations/{organization}", server.handleOrganizationGet)
}

type requestOrganizationCreate struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func (server *Server) handleOrganizationCreate(writer http.ResponseWriter, request *http.Request) {
	var body requestOrganizationCreate
	if err := decodeJSON(request, &body); err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	if err := findFirstError(domain.ValidateSlug(body.Slug), domain.ValidateName(body.Name)); err != nil {
		server.writeStorageError(writer, request, err)
		return
	}

	organization := domain.Organization{ID: domain.NewID(), Slug: body.Slug, Name: body.Name}
	err := server.database.InOrganization(request.Context(), organization.ID, func(transaction *storage.Transaction) error {
		return transaction.Organizations().Create(request.Context(), &organization)
	})
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusCreated, organization)
}

func (server *Server) handleOrganizationGet(writer http.ResponseWriter, request *http.Request) {
	organizationID, err := parsePathID(request, "organization")
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	var organization domain.Organization
	err = server.database.InOrganization(request.Context(), organizationID, func(transaction *storage.Transaction) error {
		organization, err = transaction.Organizations().Get(request.Context())
		return err
	})
	if err != nil {
		server.writeStorageError(writer, request, err)
		return
	}
	writeJSON(writer, http.StatusOK, organization)
}

func findFirstError(candidates ...error) error {
	for _, err := range candidates {
		if err != nil {
			return err
		}
	}
	return nil
}
