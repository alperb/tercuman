package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"github.com/google/uuid"

	"github.com/alperb/tercuman/internal/domain"
	"github.com/alperb/tercuman/internal/storage"
)

const requestBodyLimit = 1 << 20

type bodyError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// handleError is the single place where errors become responses. Internal
// errors are logged and returned without detail.
func (server *Server) handleError(fiberContext fiber.Ctx, err error) error {
	status, code, message := describeError(err)
	if status == fiber.StatusInternalServerError {
		server.logger.Error("request failed", "error", err, "request_id", requestid.FromContext(fiberContext))
	}
	var body bodyError
	body.Error.Code = code
	body.Error.Message = message
	return fiberContext.Status(status).JSON(body)
}

func describeError(err error) (status int, code, message string) {
	var fiberError *fiber.Error
	switch {
	case errors.Is(err, domain.ErrorValidation):
		return fiber.StatusUnprocessableEntity, "validation_failed", err.Error()
	case errors.Is(err, storage.ErrorNotFound):
		return fiber.StatusNotFound, "not_found", "resource not found"
	case errors.Is(err, storage.ErrorConflict):
		return fiber.StatusConflict, "conflict", "resource already exists"
	case errors.Is(err, storage.ErrorInvalid):
		return fiber.StatusUnprocessableEntity, "invalid", "request violates a data constraint"
	case errors.As(err, &fiberError):
		return fiberError.Code, describeStatusCode(fiberError.Code), fiberError.Message
	}
	return fiber.StatusInternalServerError, "internal", "internal server error"
}

func describeStatusCode(status int) string {
	switch status {
	case fiber.StatusNotFound:
		return "not_found"
	case fiber.StatusMethodNotAllowed:
		return "method_not_allowed"
	case fiber.StatusRequestEntityTooLarge:
		return "request_too_large"
	case fiber.StatusServiceUnavailable:
		return "unavailable"
	}
	return "http_error"
}

func decodeJSONStrictly(data []byte, destination any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

func bindJSON(fiberContext fiber.Ctx, destination any) error {
	if err := fiberContext.Bind().JSON(destination); err != nil {
		return fmt.Errorf("%w: invalid JSON body: %v", domain.ErrorValidation, err)
	}
	return nil
}

func parsePathID(fiberContext fiber.Ctx, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(fiberContext.Params(name))
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: %s must be a UUID", domain.ErrorValidation, name)
	}
	return id, nil
}
