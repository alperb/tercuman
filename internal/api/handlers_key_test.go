package api_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/alperb/tercuman/internal/daemon"
	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/jobs"
)

// TestKeyCreationFlowsThroughWorker covers the whole skeleton: the API writes
// a key and enqueues a job in one transaction, and the worker daemon picks the
// job up and creates the missing target translations.
func TestKeyCreationFlowsThroughWorker(t *testing.T) {
	server, database, url := startTestAPI(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	worker, err := jobs.NewWorker(ctx, url, database, silentLogger, 2)
	if err != nil {
		t.Fatalf("NewWorker: %v", err)
	}
	defer worker.Close()
	supervisor := daemon.NewSupervisor(silentLogger, 10*time.Second)
	supervisor.Add(jobs.Daemon("job-queue", worker.Client, 5*time.Second), daemon.Critical())
	workerContext, stopWorker := context.WithCancel(ctx)
	workerStopped := make(chan error, 1)
	go func() { workerStopped <- supervisor.Run(workerContext) }()
	defer func() {
		stopWorker()
		if err := <-workerStopped; err != nil {
			t.Errorf("worker supervisor: %v", err)
		}
	}()

	var organization domain.Organization
	requestJSON(t, server, http.MethodPost, "/v1/organizations",
		map[string]any{"slug": "acme-" + domain.NewID().String()[24:], "name": "Acme"}, http.StatusCreated, &organization)
	var project domain.Project
	requestJSON(t, server, http.MethodPost, "/v1/organizations/"+organization.ID.String()+"/projects",
		map[string]any{"slug": "web", "name": "Web", "source_locale": "en", "target_locales": []string{"de", "tr"}},
		http.StatusCreated, &project)

	projectPath := "/v1/organizations/" + organization.ID.String() + "/projects/" + project.ID.String()
	var key domain.Key
	requestJSON(t, server, http.MethodPost, projectPath+"/keys",
		map[string]any{"namespace": "home", "name": "title", "source_value": "Welcome"}, http.StatusCreated, &key)

	var keys struct {
		Keys []domain.Key `json:"keys"`
	}
	requestJSON(t, server, http.MethodGet, projectPath+"/keys", nil, http.StatusOK, &keys)
	if len(keys.Keys) != 1 || keys.Keys[0].ID != key.ID {
		t.Fatalf("keys = %+v", keys.Keys)
	}

	deadline := time.Now().Add(15 * time.Second)
	for {
		var response struct {
			Translations []domain.Translation `json:"translations"`
		}
		requestJSON(t, server, http.MethodGet, projectPath+"/keys/"+key.ID.String()+"/translations", nil, http.StatusOK, &response)
		if len(response.Translations) == 3 {
			for _, translation := range response.Translations {
				isSource := translation.Locale == "en"
				if isSource && (translation.Value == nil || *translation.Value != "Welcome") {
					t.Errorf("source translation = %+v", translation)
				}
				if !isSource && translation.Status != domain.TranslationStatusMissing {
					t.Errorf("target translation %s status = %s, want missing", translation.Locale, translation.Status)
				}
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("worker did not create missing translations; got %d translations", len(response.Translations))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func TestKeyCreateInOtherOrganizationsProjectIsNotFound(t *testing.T) {
	server, _, _ := startTestAPI(t)

	var owner, stranger domain.Organization
	requestJSON(t, server, http.MethodPost, "/v1/organizations", map[string]any{"slug": "owner-" + domain.NewID().String()[24:], "name": "Owner"}, http.StatusCreated, &owner)
	requestJSON(t, server, http.MethodPost, "/v1/organizations", map[string]any{"slug": "stranger-" + domain.NewID().String()[24:], "name": "Stranger"}, http.StatusCreated, &stranger)
	var project domain.Project
	requestJSON(t, server, http.MethodPost, "/v1/organizations/"+owner.ID.String()+"/projects",
		map[string]any{"slug": "web", "name": "Web", "source_locale": "en"}, http.StatusCreated, &project)

	requestJSON(t, server, http.MethodPost, "/v1/organizations/"+stranger.ID.String()+"/projects/"+project.ID.String()+"/keys",
		map[string]any{"name": "smuggled"}, http.StatusNotFound, nil)
}
