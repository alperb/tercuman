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
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/alperb/tercuman/internal/api"
	"github.com/alperb/tercuman/internal/jobs"
	"github.com/alperb/tercuman/internal/storage"
)

var silentLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

func startTestAPI(t *testing.T) (*fiber.App, *storage.Database, string) {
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
	return api.NewServer(database, jobClient, silentLogger).Application(), database, url
}

func sendRequest(t *testing.T, application *fiber.App, method, path string, body any, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, reader)
	request.Header.Set("Content-Type", "application/json")
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response, err := application.Test(request, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer response.Body.Close()
	content, _ := io.ReadAll(response.Body)
	return response, content
}

func requestJSON(t *testing.T, application *fiber.App, method, path string, body any, wantStatus int, destination any) http.Header {
	t.Helper()
	response, content := sendRequest(t, application, method, path, body, nil)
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

type bodyErrorForTest struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func TestHealthAndReadiness(t *testing.T) {
	application, _, _ := startTestAPI(t)
	var health, readiness map[string]string
	requestJSON(t, application, http.MethodGet, "/healthz", nil, http.StatusOK, &health)
	requestJSON(t, application, http.MethodGet, "/readyz", nil, http.StatusOK, &readiness)
	if health["status"] != "ok" || readiness["status"] != "ready" {
		t.Fatalf("health = %v, readiness = %v", health, readiness)
	}
}

func TestRequestIDIsGeneratedOrKept(t *testing.T) {
	application, _, _ := startTestAPI(t)
	if header := requestJSON(t, application, http.MethodGet, "/healthz", nil, http.StatusOK, nil); header.Get("X-Request-ID") == "" {
		t.Fatal("response has no generated X-Request-ID")
	}
	response, _ := sendRequest(t, application, http.MethodGet, "/healthz", nil, map[string]string{"X-Request-ID": "trace-123"})
	if got := response.Header.Get("X-Request-ID"); got != "trace-123" {
		t.Fatalf("X-Request-ID = %q, want the incoming trace-123", got)
	}
}

func TestUnknownRouteReturnsStructuredNotFound(t *testing.T) {
	application, _, _ := startTestAPI(t)
	var body bodyErrorForTest
	requestJSON(t, application, http.MethodGet, "/v1/nothing-here", nil, http.StatusNotFound, &body)
	if body.Error.Code != "not_found" {
		t.Fatalf("error body = %+v, want code not_found", body)
	}
}
