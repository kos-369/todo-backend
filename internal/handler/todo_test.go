package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kos-369/todo-backend/internal/handler"
	"github.com/kos-369/todo-backend/internal/todo"
)

// fakeTodoService returns fixed results, standing in for the service.
type fakeTodoService struct {
	todos        []todo.Todo
	todo         todo.Todo
	created      todo.Todo
	err          error
	getID        int64
	createCalled bool
	updateID     int64
	updatePatch  todo.Patch
}

func (f *fakeTodoService) List(context.Context) ([]todo.Todo, error) {
	return f.todos, f.err
}

func (f *fakeTodoService) Get(_ context.Context, id int64) (todo.Todo, error) {
	f.getID = id
	return f.todo, f.err
}

func (f *fakeTodoService) Create(_ context.Context, _ string, _ *string, _ *time.Time) (todo.Todo, error) {
	f.createCalled = true
	return f.created, f.err
}

func (f *fakeTodoService) Update(_ context.Context, id int64, p todo.Patch) (todo.Todo, error) {
	f.updateID = id
	f.updatePatch = p
	return f.todo, f.err
}

func TestListTodos(t *testing.T) {
	memo := "memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		name            string
		svc             *fakeTodoService
		wantStatus      int
		wantContentType string
		wantBody        string
		wantLog         string // substring expected in logs; empty means expect no logs
	}{
		{
			name: "todos",
			svc: &fakeTodoService{todos: []todo.Todo{
				{ID: 2, Title: "new", Description: &memo, Completed: true, DueDate: &due, CreatedAt: created, UpdatedAt: created},
				{ID: 1, Title: "old", CreatedAt: created, UpdatedAt: created},
			}},
			wantStatus:      http.StatusOK,
			wantContentType: "application/json",
			wantBody: `{"todos": [
				{"id": 2, "title": "new", "description": "memo", "completed": true, "dueDate": "2026-12-31",
				 "createdAt": "2026-01-02T03:04:05Z", "updatedAt": "2026-01-02T03:04:05Z"},
				{"id": 1, "title": "old", "description": null, "completed": false, "dueDate": null,
				 "createdAt": "2026-01-02T03:04:05Z", "updatedAt": "2026-01-02T03:04:05Z"}
			]}`,
		},
		{
			name:            "no todos",
			svc:             &fakeTodoService{todos: []todo.Todo{}},
			wantStatus:      http.StatusOK,
			wantContentType: "application/json",
			wantBody:        `{"todos": []}`,
		},
		{
			name:            "service error",
			svc:             &fakeTodoService{err: errors.New("connection refused")},
			wantStatus:      http.StatusInternalServerError,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 500, "title": "Internal Server Error"}`,
			wantLog:         "connection refused",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/todos", nil)
			rec := httptest.NewRecorder()
			var logBuf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

			// The API doesn't use the Pinger, so it is nil.
			handler.New(logger, nil, tt.svc).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Content-Type"); got != tt.wantContentType {
				t.Errorf("Content-Type = %q, want %q", got, tt.wantContentType)
			}
			assertJSONEqual(t, rec.Body.String(), tt.wantBody)
			if tt.wantLog == "" && logBuf.Len() > 0 {
				t.Errorf("unexpected log: %s", logBuf.String())
			}
			if tt.wantLog != "" && !strings.Contains(logBuf.String(), tt.wantLog) {
				t.Errorf("log = %q, want substring %q", logBuf.String(), tt.wantLog)
			}
		})
	}
}

func TestCreateTodo(t *testing.T) {
	memo := "memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		name            string
		body            string
		svc             *fakeTodoService
		wantStatus      int
		wantContentType string
		wantBody        string
		wantLog         string
		wantCalled      bool
	}{
		{
			name: "created",
			body: `{"title": "buy milk", "description": "memo", "dueDate": "2026-12-31"}`,
			svc: &fakeTodoService{created: todo.Todo{
				ID: 1, Title: "buy milk", Description: &memo, DueDate: &due,
				CreatedAt: createdAt, UpdatedAt: createdAt,
			}},
			wantStatus:      http.StatusCreated,
			wantContentType: "application/json",
			wantBody: `{"id": 1, "title": "buy milk", "description": "memo", "completed": false,
				"dueDate": "2026-12-31", "createdAt": "2026-01-02T03:04:05Z", "updatedAt": "2026-01-02T03:04:05Z"}`,
			wantCalled: true,
		},
		{
			name:            "invalid title",
			body:            `{"title": "   "}`,
			svc:             &fakeTodoService{err: todo.ErrInvalidTitle},
			wantStatus:      http.StatusBadRequest,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 400, "title": "Bad Request", "detail": "title must be 1 to 255 characters"}`,
			wantCalled:      true,
		},
		{
			name:            "invalid JSON",
			body:            `{invalid`,
			svc:             &fakeTodoService{},
			wantStatus:      http.StatusBadRequest,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 400, "title": "Bad Request", "detail": "invalid request body"}`,
			wantCalled:      false,
		},
		{
			name:            "service error",
			body:            `{"title": "buy milk"}`,
			svc:             &fakeTodoService{err: errors.New("connection refused")},
			wantStatus:      http.StatusInternalServerError,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 500, "title": "Internal Server Error"}`,
			wantLog:         "connection refused",
			wantCalled:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/todos", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			var logBuf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

			handler.New(logger, nil, tt.svc).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Content-Type"); got != tt.wantContentType {
				t.Errorf("Content-Type = %q, want %q", got, tt.wantContentType)
			}
			assertJSONEqual(t, rec.Body.String(), tt.wantBody)
			if tt.svc.createCalled != tt.wantCalled {
				t.Errorf("createCalled = %v, want %v", tt.svc.createCalled, tt.wantCalled)
			}
			if tt.wantLog == "" && logBuf.Len() > 0 {
				t.Errorf("unexpected log: %s", logBuf.String())
			}
			if tt.wantLog != "" && !strings.Contains(logBuf.String(), tt.wantLog) {
				t.Errorf("log = %q, want substring %q", logBuf.String(), tt.wantLog)
			}
		})
	}
}

func TestGetTodo(t *testing.T) {
	memo := "memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		name            string
		path            string
		svc             *fakeTodoService
		wantStatus      int
		wantContentType string
		wantBody        string
		wantLog         string
		wantGetID       int64
	}{
		{
			name: "found",
			path: "/api/todos/42",
			svc: &fakeTodoService{todo: todo.Todo{
				ID: 42, Title: "buy milk", Description: &memo, DueDate: &due,
				CreatedAt: createdAt, UpdatedAt: createdAt,
			}},
			wantStatus:      http.StatusOK,
			wantContentType: "application/json",
			wantBody: `{"id": 42, "title": "buy milk", "description": "memo", "completed": false,
				"dueDate": "2026-12-31", "createdAt": "2026-01-02T03:04:05Z", "updatedAt": "2026-01-02T03:04:05Z"}`,
			wantGetID: 42,
		},
		{
			name:            "not found",
			path:            "/api/todos/999",
			svc:             &fakeTodoService{err: todo.ErrNotFound},
			wantStatus:      http.StatusNotFound,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 404, "title": "Not Found", "detail": "todo not found"}`,
			wantGetID:       999,
		},
		{
			name:            "invalid id",
			path:            "/api/todos/abc",
			svc:             &fakeTodoService{},
			wantStatus:      http.StatusBadRequest,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 400, "title": "Bad Request", "detail": "invalid request parameter"}`,
			wantGetID:       0,
		},
		{
			name:            "service error",
			path:            "/api/todos/1",
			svc:             &fakeTodoService{err: errors.New("connection refused")},
			wantStatus:      http.StatusInternalServerError,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 500, "title": "Internal Server Error"}`,
			wantLog:         "connection refused",
			wantGetID:       1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			var logBuf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

			handler.New(logger, nil, tt.svc).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Content-Type"); got != tt.wantContentType {
				t.Errorf("Content-Type = %q, want %q", got, tt.wantContentType)
			}
			assertJSONEqual(t, rec.Body.String(), tt.wantBody)
			if tt.svc.getID != tt.wantGetID {
				t.Errorf("getID = %d, want %d", tt.svc.getID, tt.wantGetID)
			}
			if tt.wantLog == "" && logBuf.Len() > 0 {
				t.Errorf("unexpected log: %s", logBuf.String())
			}
			if tt.wantLog != "" && !strings.Contains(logBuf.String(), tt.wantLog) {
				t.Errorf("log = %q, want substring %q", logBuf.String(), tt.wantLog)
			}
		})
	}
}

func TestUpdateTodo(t *testing.T) {
	memo := "memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	createdAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	updatedAt := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)

	tests := []struct {
		name            string
		path            string
		body            string
		svc             *fakeTodoService
		wantStatus      int
		wantContentType string
		wantBody        string
		wantLog         string
		wantUpdateID    int64 // 0 means the service must not be called
	}{
		{
			name: "updated",
			path: "/api/todos/42",
			body: `{"completed": true}`,
			svc: &fakeTodoService{todo: todo.Todo{
				ID: 42, Title: "buy milk", Description: &memo, Completed: true, DueDate: &due,
				CreatedAt: createdAt, UpdatedAt: updatedAt,
			}},
			wantStatus:      http.StatusOK,
			wantContentType: "application/json",
			wantBody: `{"id": 42, "title": "buy milk", "description": "memo", "completed": true,
						"dueDate": "2026-12-31", "createdAt": "2026-01-02T03:04:05Z", "updatedAt": "2026-02-03T04:05:06Z"}`,
			wantUpdateID: 42,
		},
		{
			name:            "invalid title",
			path:            "/api/todos/42",
			body:            `{"title": "   "}`,
			svc:             &fakeTodoService{err: todo.ErrInvalidTitle},
			wantStatus:      http.StatusBadRequest,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 400, "title": "Bad Request", "detail": "title must be 1 to 255 characters"}`,
			wantUpdateID:    42,
		},
		{
			name:            "invalid JSON",
			path:            "/api/todos/42",
			body:            `{invalid`,
			svc:             &fakeTodoService{},
			wantStatus:      http.StatusBadRequest,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 400, "title": "Bad Request", "detail": "invalid request body"}`,
		},
		{
			name:            "invalid date",
			path:            "/api/todos/42",
			body:            `{"dueDate": "2026/12/31"}`,
			svc:             &fakeTodoService{},
			wantStatus:      http.StatusBadRequest,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 400, "title": "Bad Request", "detail": "invalid request body"}`,
		},
		{
			name:            "invalid id",
			path:            "/api/todos/abc",
			body:            `{"completed": true}`,
			svc:             &fakeTodoService{},
			wantStatus:      http.StatusBadRequest,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 400, "title": "Bad Request", "detail": "invalid request parameter"}`,
		},
		{
			name:            "not found",
			path:            "/api/todos/999",
			body:            `{"completed": true}`,
			svc:             &fakeTodoService{err: todo.ErrNotFound},
			wantStatus:      http.StatusNotFound,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 404, "title": "Not Found", "detail": "todo not found"}`,
			wantUpdateID:    999,
		},
		{
			name:            "service error",
			path:            "/api/todos/42",
			body:            `{"completed": true}`,
			svc:             &fakeTodoService{err: errors.New("connection refused")},
			wantStatus:      http.StatusInternalServerError,
			wantContentType: "application/problem+json",
			wantBody:        `{"status": 500, "title": "Internal Server Error"}`,
			wantLog:         "connection refused",
			wantUpdateID:    42,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPatch, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			var logBuf bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

			handler.New(logger, nil, tt.svc).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Content-Type"); got != tt.wantContentType {
				t.Errorf("Content-Type = %q, want = %q", got, tt.wantContentType)
			}
			assertJSONEqual(t, rec.Body.String(), tt.wantBody)
			if tt.svc.updateID != tt.wantUpdateID {
				t.Errorf("updateID = %d, want %d", tt.svc.updateID, tt.wantUpdateID)
			}
			if tt.wantLog == "" && logBuf.Len() > 0 {
				t.Errorf("unexpected log: %s", logBuf.String())
			}
			if tt.wantLog != "" && !strings.Contains(logBuf.String(), tt.wantLog) {
				t.Errorf("log = %q, want substring %q", logBuf.String(), tt.wantLog)
			}
		})
	}
}

// TestUpdateTodoPatch checks that omitted, null, and set fields reach the service as different changes.
func TestUpdateTodoPatch(t *testing.T) {
	memo := "memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		body string
		want todo.Patch
	}{
		{
			name: "omitted",
			body: `{}`,
			want: todo.Patch{},
		},
		{
			name: "null",
			body: `{"description": null, "dueDate": null}`,
			want: todo.Patch{
				Description: todo.Change[*string]{Set: true},
				DueDate:     todo.Change[*time.Time]{Set: true},
			},
		},
		{
			name: "values",
			body: `{"title": "buy milk", "description": "memo", "completed": true, "dueDate": "2026-12-31"}`,
			want: todo.Patch{
				Title:       todo.Change[string]{Set: true, Value: "buy milk"},
				Description: todo.Change[*string]{Set: true, Value: &memo},
				Completed:   todo.Change[bool]{Set: true, Value: true},
				DueDate:     todo.Change[*time.Time]{Set: true, Value: &due},
			},
		},
		{
			name: "completed false",
			body: `{"completed": false}`,
			want: todo.Patch{Completed: todo.Change[bool]{Set: true}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPatch, "/api/todos/42", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			svc := &fakeTodoService{}

			handler.New(slog.New(slog.DiscardHandler), nil, svc).ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if !reflect.DeepEqual(svc.updatePatch, tt.want) {
				t.Errorf("patch = %+v, want %+v", svc.updatePatch, tt.want)
			}
		})
	}
}

// assertJSONEqual compares JSON by value, so key order and spacing don't matter.
func assertJSONEqual(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("invalid JSON %q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("invalid want JSON: %v", err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("body = %s, want %s", got, want)
	}
}
