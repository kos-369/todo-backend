package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/kos-369/todo-backend/internal/handler/internal/oapigen"
	"github.com/kos-369/todo-backend/internal/todo"
)

// TodoService is the part of service.TodoService the handler needs.
type TodoService interface {
	List(ctx context.Context) ([]todo.Todo, error)
	Get(ctx context.Context, id int64) (todo.Todo, error)
	Create(ctx context.Context, title string, description *string, dueDate *time.Time) (todo.Todo, error)
	Update(ctx context.Context, id int64, p todo.Patch) (todo.Todo, error)
}

// todoHandler implements oapigen.ServerInterface.
type todoHandler struct {
	logger *slog.Logger
	todos  TodoService
}

func (h *todoHandler) ListTodos(w http.ResponseWriter, r *http.Request) {
	todos, err := h.todos.List(r.Context())
	if err != nil {
		writeInternalError(w, r, h.logger, err)
		return
	}
	// Non-nil, so an empty list stays [] rather than null in JSON.
	res := make([]oapigen.Todo, 0, len(todos))
	for _, t := range todos {
		res = append(res, toAPITodo(t))
	}
	writeJSON(w, http.StatusOK, oapigen.TodoList{Todos: res})
}

func (h *todoHandler) GetTodo(w http.ResponseWriter, r *http.Request, id int64) {
	t, err := h.todos.Get(r.Context(), id)
	if errors.Is(err, todo.ErrNotFound) {
		writeProblem(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeInternalError(w, r, h.logger, err)
		return
	}
	writeJSON(w, http.StatusOK, toAPITodo(t))
}

func (h *todoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	var body oapigen.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeProblem(w, http.StatusBadRequest, "invalid request body")
		return
	}
	var dueDate *time.Time
	if body.DueDate != nil {
		d := body.DueDate.Time
		dueDate = &d
	}
	created, err := h.todos.Create(r.Context(), body.Title, body.Description, dueDate)
	if errors.Is(err, todo.ErrInvalidTitle) {
		writeProblem(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeInternalError(w, r, h.logger, err)
		return
	}
	writeJSON(w, http.StatusCreated, toAPITodo(created))
}

func (h *todoHandler) UpdateTodo(w http.ResponseWriter, r *http.Request, id int64) {
	var body oapigen.UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeProblem(w, http.StatusBadRequest, "invalid request body")
		return
	}
	updated, err := h.todos.Update(r.Context(), id, toPatch(body))
	if errors.Is(err, todo.ErrInvalidTitle) {
		writeProblem(w, http.StatusBadRequest, err.Error())
		return
	}
	if errors.Is(err, todo.ErrNotFound) {
		writeProblem(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		writeInternalError(w, r, h.logger, err)
		return
	}
	writeJSON(w, http.StatusOK, toAPITodo(updated))
}

// toPatch converts the request to a todo.Patch. Omitted fields are left unset.
func toPatch(body oapigen.UpdateTodoRequest) todo.Patch {
	var p todo.Patch
	if body.Title != nil {
		p.Title = todo.Change[string]{Set: true, Value: *body.Title}
	}
	if body.Completed != nil {
		p.Completed = todo.Change[bool]{Set: true, Value: *body.Completed}
	}
	if body.Description.IsSpecified() {
		p.Description.Set = true
		// Get fails for null, so Value stays nil and the field is cleared.
		if v, err := body.Description.Get(); err == nil {
			p.Description.Value = &v
		}
	}
	if body.DueDate.IsSpecified() {
		p.DueDate.Set = true
		if v, err := body.DueDate.Get(); err == nil {
			p.DueDate.Value = &v.Time
		}
	}
	return p
}

func toAPITodo(t todo.Todo) oapigen.Todo {
	a := oapigen.Todo{
		ID:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Completed:   t.Completed,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
	if t.DueDate != nil {
		a.DueDate = &openapi_types.Date{Time: *t.DueDate}
	}
	return a
}
