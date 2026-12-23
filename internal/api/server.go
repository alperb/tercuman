package api

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/alperb/tercuman/internal/jobs"
	"github.com/alperb/tercuman/internal/storage"
)

type Server struct {
	database  *storage.Database
	jobClient *jobs.ClientInsert
	logger    *slog.Logger
}

func NewServer(database *storage.Database, jobClient *jobs.ClientInsert, logger *slog.Logger) *Server {
	return &Server{database: database, jobClient: jobClient, logger: logger}
}

// Handler has no authentication yet: it must not be exposed publicly until
// API tokens land (ADR 0030).
func (server *Server) Handler() http.Handler {
	router := http.NewServeMux()
	router.HandleFunc("GET /healthz", server.handleHealth)
	router.HandleFunc("GET /readyz", server.handleReadiness)
	server.registerOrganizationRoutes(router)
	server.registerProjectRoutes(router)
	server.registerKeyRoutes(router)
	return withRequestID(server.withRequestLogging(server.withRecovery(router)))
}

func (server *Server) handleHealth(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ok"})
}

func (server *Server) handleReadiness(writer http.ResponseWriter, request *http.Request) {
	if err := server.database.Ping(request.Context()); err != nil {
		writeError(writer, http.StatusServiceUnavailable, "database_unavailable", "database is not reachable")
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ready"})
}

type contextKey int

const contextKeyRequestID contextKey = iota

func requestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(contextKeyRequestID).(string)
	return requestID
}
