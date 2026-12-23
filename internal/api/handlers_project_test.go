package api_test

import (
	"net/http"
	"testing"

	"github.com/alperb/tercuman/internal/domain"
)

func TestOrganizationAndProjectEndpoints(t *testing.T) {
	server, _, _ := startTestAPI(t)

	var organization domain.Organization
	requestJSON(t, server, http.MethodPost, "/v1/organizations",
		map[string]any{"slug": "acme-" + domain.NewID().String()[24:], "name": "Acme"}, http.StatusCreated, &organization)
	var fetchedOrganization domain.Organization
	requestJSON(t, server, http.MethodGet, "/v1/organizations/"+organization.ID.String(), nil, http.StatusOK, &fetchedOrganization)
	if fetchedOrganization.ID != organization.ID {
		t.Fatalf("fetched organization = %+v", fetchedOrganization)
	}

	organizationPath := "/v1/organizations/" + organization.ID.String()
	var project domain.Project
	requestJSON(t, server, http.MethodPost, organizationPath+"/projects",
		map[string]any{"slug": "web", "name": "Web", "source_locale": "en_US", "target_locales": []string{"tr-TR", "de", "de"}},
		http.StatusCreated, &project)
	if project.SourceLocale != "en-US" || len(project.TargetLocales) != 2 {
		t.Fatalf("project = %+v, want normalized en-US and de-duplicated targets", project)
	}

	var projects struct {
		Projects []domain.Project `json:"projects"`
	}
	requestJSON(t, server, http.MethodGet, organizationPath+"/projects", nil, http.StatusOK, &projects)
	if len(projects.Projects) != 1 || projects.Projects[0].ID != project.ID {
		t.Fatalf("projects = %+v", projects.Projects)
	}

	requestJSON(t, server, http.MethodPost, organizationPath+"/projects",
		map[string]any{"slug": "web", "name": "Web again", "source_locale": "en"}, http.StatusConflict, nil)
	requestJSON(t, server, http.MethodPost, organizationPath+"/projects",
		map[string]any{"slug": "same", "name": "Same", "source_locale": "en", "target_locales": []string{"en"}}, http.StatusUnprocessableEntity, nil)
	requestJSON(t, server, http.MethodPost, organizationPath+"/projects",
		map[string]any{"slug": "bad", "name": "Bad", "source_locale": "not a locale!"}, http.StatusUnprocessableEntity, nil)
}

func TestProjectOfOtherOrganizationIsNotFound(t *testing.T) {
	server, _, _ := startTestAPI(t)

	var owner, stranger domain.Organization
	requestJSON(t, server, http.MethodPost, "/v1/organizations", map[string]any{"slug": "owner-" + domain.NewID().String()[24:], "name": "Owner"}, http.StatusCreated, &owner)
	requestJSON(t, server, http.MethodPost, "/v1/organizations", map[string]any{"slug": "stranger-" + domain.NewID().String()[24:], "name": "Stranger"}, http.StatusCreated, &stranger)
	var project domain.Project
	requestJSON(t, server, http.MethodPost, "/v1/organizations/"+owner.ID.String()+"/projects",
		map[string]any{"slug": "web", "name": "Web", "source_locale": "en"}, http.StatusCreated, &project)

	requestJSON(t, server, http.MethodGet, "/v1/organizations/"+stranger.ID.String()+"/projects/"+project.ID.String(), nil, http.StatusNotFound, nil)
}

func TestInvalidPathIDReturnsStructuredError(t *testing.T) {
	server, _, _ := startTestAPI(t)

	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	requestJSON(t, server, http.MethodGet, "/v1/organizations/not-a-uuid", nil, http.StatusUnprocessableEntity, &body)
	if body.Error.Code != "validation_failed" || body.Error.Message == "" {
		t.Fatalf("error body = %+v", body)
	}
}
