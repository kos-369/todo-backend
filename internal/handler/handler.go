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

	strict := oapigen.NewStrictHandlerWithOptions(
		&todoHandler{todos: todos},
		nil,
		oapigen.StrictHTTPServerOptions{
			RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
				writeProblem(w, http.StatusBadRequest, "invalid request body")
			},
			ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				// Log the cause; don't expose internal details to the client.
				logger.Error("API request failed", "method", r.Method, "path", r.URL.Path, "error", err)
				writeProblem(w, http.StatusInternalServerError, "")
			},
		},
	)
	return oapigen.HandlerWithOptions(strict, oapigen.StdHTTPServerOptions{
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, _ error) {
			writeProblem(w, http.StatusBadRequest, "invalid request parameter")
		},
	})
}

func writeProblem(w http.ResponseWriter, status int, detail string) {
	p := oapigen.ProblemDetails{
		Status: status,
		Title:  http.StatusText(status),
	}
	if detail != "" {
		p.Detail = &detail
	}
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(p); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}
