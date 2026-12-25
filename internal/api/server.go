package api

import (
	"log/slog"

	"github.com/gofiber/fiber/v3"
	recoverer "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"

	"github.com/alperb/tercuman/internal/jobs"
	"github.com/alperb/tercuman/internal/storage"
)

type Server struct {
	database    *storage.Database
	jobClient   *jobs.ClientInsert
	logger      *slog.Logger
	application *fiber.App
}

// NewServer has no authentication yet: the API must not be exposed publicly
// until API tokens land (ADR 0030).
func NewServer(database *storage.Database, jobClient *jobs.ClientInsert, logger *slog.Logger) *Server {
	server := &Server{database: database, jobClient: jobClient, logger: logger}
	server.application = fiber.New(fiber.Config{
		BodyLimit:    requestBodyLimit,
		JSONDecoder:  decodeJSONStrictly,
		ErrorHandler: server.handleError,
	})
	server.application.Use(
		requestid.New(),
		server.logRequest,
		recoverer.New(recoverer.Config{EnableStackTrace: true, StackTraceHandler: server.logPanic}),
	)
	server.application.Get("/healthz", server.handleHealth)
	server.application.Get("/readyz", server.handleReadiness)
	server.registerOrganizationRoutes()
	server.registerProjectRoutes()
	server.registerKeyRoutes()
	return server
}

func (server *Server) Application() *fiber.App { return server.application }

func (server *Server) handleHealth(fiberContext fiber.Ctx) error {
	return fiberContext.JSON(fiber.Map{"status": "ok"})
}

func (server *Server) handleReadiness(fiberContext fiber.Ctx) error {
	if err := server.database.Ping(fiberContext.Context()); err != nil {
		return fiber.NewError(fiber.StatusServiceUnavailable, "database is not reachable")
	}
	return fiberContext.JSON(fiber.Map{"status": "ready"})
}
