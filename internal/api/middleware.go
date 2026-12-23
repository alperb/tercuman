package api

import (
	"runtime/debug"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func (server *Server) logRequest(fiberContext fiber.Ctx) error {
	startedAt := time.Now()
	err := fiberContext.Next()
	// The error handler writes the response after the middleware chain
	// returns, so a failed request's status comes from its error.
	status := fiberContext.Response().StatusCode()
	if err != nil {
		status, _, _ = describeError(err)
	}
	server.logger.Info("http request",
		"method", fiberContext.Method(),
		"path", fiberContext.Path(),
		"status", status,
		"duration", time.Since(startedAt),
		"request_id", requestid.FromContext(fiberContext))
	return err
}

func (server *Server) logPanic(fiberContext fiber.Ctx, panicValue any) {
	server.logger.Error("http handler panicked",
		"panic", panicValue,
		"stack", string(debug.Stack()),
		"request_id", requestid.FromContext(fiberContext))
}
