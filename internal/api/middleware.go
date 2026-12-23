package api

import (
	"context"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/alperb/tercuman/internal/domain"
)

var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)

// withRequestID keeps a well-formed incoming X-Request-ID so traces can be
// followed across services, and generates one otherwise.
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		requestID := request.Header.Get("X-Request-ID")
		if !requestIDPattern.MatchString(requestID) {
			requestID = domain.NewID().String()
		}
		writer.Header().Set("X-Request-ID", requestID)
		next.ServeHTTP(writer, request.WithContext(context.WithValue(request.Context(), contextKeyRequestID, requestID)))
	})
}

type recorderStatus struct {
	http.ResponseWriter
	status int
}

func (recorder *recorderStatus) WriteHeader(status int) {
	recorder.status = status
	recorder.ResponseWriter.WriteHeader(status)
}

func (server *Server) withRequestLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		startedAt := time.Now()
		recorder := &recorderStatus{ResponseWriter: writer, status: http.StatusOK}
		next.ServeHTTP(recorder, request)
		server.logger.Info("http request",
			"method", request.Method,
			"path", request.URL.Path,
			"status", recorder.status,
			"duration", time.Since(startedAt),
			"request_id", requestIDFromContext(request.Context()))
	})
}

func (server *Server) withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				if recovered == http.ErrAbortHandler {
					panic(recovered)
				}
				server.logger.Error("http handler panicked", "panic", recovered, "stack", string(debug.Stack()),
					"request_id", requestIDFromContext(request.Context()))
				writeError(writer, http.StatusInternalServerError, "internal", "internal server error")
			}
		}()
		next.ServeHTTP(writer, request)
	})
}
