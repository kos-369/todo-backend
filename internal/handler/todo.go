package handler

import (
	"context"
	"errors"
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
}

// todoHandler implements the todo operations of oapigen.StrictServerInterface.
type todoHandler struct {
	todos TodoService
}

func (h *todoHandler) ListTodos(ctx context.Context, _ oapigen.ListTodosRequestObject) (oapigen.ListTodosResponseObject, error) {
	todos, err := h.todos.List(ctx)
	if err != nil {
		return nil, err
	}
	// Non-nil, so an empty list stays [] rather than null in JSON.
	res := make([]oapigen.Todo, 0, len(todos))
	for _, t := range todos {
		res = append(res, toAPITodo(t))
	}
	return oapigen.ListTodos200JSONResponse{Todos: res}, nil
}

func (h *todoHandler) GetTodo(ctx context.Context, request oapigen.GetTodoRequestObject) (oapigen.GetTodoResponseObject, error) {
	t, err := h.todos.Get(ctx, request.ID)
	if errors.Is(err, todo.ErrNotFound) {
		detail := err.Error()
		return oapigen.GetTodo404ApplicationProblemPlusJSONResponse{
			Status: http.StatusNotFound,
			Title:  http.StatusText(http.StatusNotFound),
			Detail: &detail,
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return oapigen.GetTodo200JSONResponse(toAPITodo(t)), nil
}

func (h *todoHandler) CreateTodo(ctx context.Context, request oapigen.CreateTodoRequestObject) (oapigen.CreateTodoResponseObject, error) {
	var dueDate *time.Time
	if request.Body.DueDate != nil {
		d := request.Body.DueDate.Time
		dueDate = &d
	}
	created, err := h.todos.Create(ctx, request.Body.Title, request.Body.Description, dueDate)
	if errors.Is(err, todo.ErrInvalidTitle) {
		detail := err.Error()
		return oapigen.CreateTodo400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse: oapigen.ProblemApplicationProblemPlusJSONResponse{
				Status: http.StatusBadRequest,
				Title:  http.StatusText(http.StatusBadRequest),
				Detail: &detail,
			},
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return oapigen.CreateTodo201JSONResponse(toAPITodo(created)), nil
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
