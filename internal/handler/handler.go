// Package handler serves the HTTP API defined in api/openapi.yaml.
package handler

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/kos-369/todo-backend/internal/handler/internal/oapigen"
)

// New returns all HTTP routes: the health checks and the API.
func New(logger *slog.Logger, db Pinger, todos TodoService) http.Handler {
	mux := http.NewServeMux()
	registerHealth(mux, logger, db)

	return oapigen.HandlerWithOptions(&todoHandler{logger: logger, todos: todos}, oapigen.StdHTTPServerOptions{
		BaseRouter: mux,
		// Called when a path parameter such as {id} can't be parsed.
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
			writeProblem(w, http.StatusBadRequest, "invalid request parameter")
		},
	})
}

// writeJSON writes v as a JSON response body.
func writeJSON(w http.ResponseWriter, status int, v any) {
	write(w, status, "application/json", v)
}

// writeProblem writes an RFC 9457 Problem Details response. An empty detail is omitted.
func writeProblem(w http.ResponseWriter, status int, detail string) {
	p := oapigen.ProblemDetails{
		Status: status,
		Title:  http.StatusText(status),
	}
	if detail != "" {
		p.Detail = &detail
	}
	write(w, status, "application/problem+json", p)
}

// writeInternalError logs the cause and returns a 500 without exposing internal details to the client.
func writeInternalError(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error) {
	logger.Error("API request failed", "method", r.Method, "path", r.URL.Path, "error", err)
	writeProblem(w, http.StatusInternalServerError, "")
}

// write encodes v before sending the headers, so an encoding error can still become a 500.
func write(w http.ResponseWriter, status int, contentType string, v any) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(v); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}
