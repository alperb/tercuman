package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/alperb/tercuman/internal/api"
	"github.com/alperb/tercuman/internal/jobs"
	"github.com/alperb/tercuman/internal/storage"
)

var silentLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

func startTestAPI(t *testing.T) (*httptest.Server, *storage.Database, string) {
	t.Helper()
	url := os.Getenv("TERCUMAN_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TERCUMAN_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	database, err := storage.Open(ctx, url, silentLogger)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := database.Migrate(ctx, silentLogger, jobs.MigrationStep(database)); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	jobClient, err := jobs.NewClientInsert(database, silentLogger)
	if err != nil {
		t.Fatalf("NewClientInsert: %v", err)
	}
	server := httptest.NewServer(api.NewServer(database, jobClient, silentLogger).Handler())
	t.Cleanup(server.Close)
	return server, database, url
}

func requestJSON(t *testing.T, server *httptest.Server, method, path string, body any, wantStatus int, destination any) http.Header {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	request, err := http.NewRequest(method, server.URL+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)
	if response.StatusCode != wantStatus {
		t.Fatalf("%s %s = %d %s, want %d", method, path, response.StatusCode, content, wantStatus)
	}
	if destination != nil {
		if err := json.Unmarshal(content, destination); err != nil {
			t.Fatalf("decode %s: %v", content, err)
		}
	}
	return response.Header
}

func TestHealthAndReadiness(t *testing.T) {
	server, _, _ := startTestAPI(t)
	var health, readiness map[string]string
	requestJSON(t, server, http.MethodGet, "/healthz", nil, http.StatusOK, &health)
	requestJSON(t, server, http.MethodGet, "/readyz", nil, http.StatusOK, &readiness)
	if health["status"] != "ok" || readiness["status"] != "ready" {
		t.Fatalf("health = %v, readiness = %v", health, readiness)
	}
}

func TestRequestIDIsGeneratedOrKept(t *testing.T) {
	server, _, _ := startTestAPI(t)
	if header := requestJSON(t, server, http.MethodGet, "/healthz", nil, http.StatusOK, nil); header.Get("X-Request-ID") == "" {
		t.Fatal("response has no generated X-Request-ID")
	}

	request, _ := http.NewRequest(http.MethodGet, server.URL+"/healthz", nil)
	request.Header.Set("X-Request-ID", "trace-123")
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if got := response.Header.Get("X-Request-ID"); got != "trace-123" {
		t.Fatalf("X-Request-ID = %q, want the incoming trace-123", got)
	}
}
