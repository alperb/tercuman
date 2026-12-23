package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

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

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, code, message string) {
	var body bodyError
	body.Error.Code = code
	body.Error.Message = message
	writeJSON(writer, status, body)
}

// writeStorageError hides internal error details from clients and logs them instead.
func (server *Server) writeStorageError(writer http.ResponseWriter, request *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrorValidation):
		writeError(writer, http.StatusUnprocessableEntity, "validation_failed", err.Error())
	case errors.Is(err, storage.ErrorNotFound):
		writeError(writer, http.StatusNotFound, "not_found", "resource not found")
	case errors.Is(err, storage.ErrorConflict):
		writeError(writer, http.StatusConflict, "conflict", "resource already exists")
	case errors.Is(err, storage.ErrorInvalid):
		writeError(writer, http.StatusUnprocessableEntity, "invalid", "request violates a data constraint")
	default:
		server.logger.Error("request failed", "error", err, "request_id", requestIDFromContext(request.Context()))
		writeError(writer, http.StatusInternalServerError, "internal", "internal server error")
	}
}

func decodeJSON(request *http.Request, destination any) error {
	decoder := json.NewDecoder(io.LimitReader(request.Body, requestBodyLimit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("%w: invalid JSON body: %v", domain.ErrorValidation, err)
	}
	return nil
}

func parsePathID(request *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(request.PathValue(name))
	if err != nil {
		return uuid.Nil, fmt.Errorf("%w: %s must be a UUID", domain.ErrorValidation, name)
	}
	return id, nil
}
