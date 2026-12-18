// Package service holds the use cases. It sits between the handler and the repository.
package service

import (
	"context"
	"time"

	"github.com/kos-369/todo-backend/internal/todo"
)

// TodoRepository is the storage TodoService needs.
// It is defined here, by the user of the interface, so the service doesn't depend on the repository package.
type TodoRepository interface {
	List(ctx context.Context) ([]todo.Todo, error)
	Get(ctx context.Context, id int64) (todo.Todo, error)
	Create(ctx context.Context, t todo.Todo) (todo.Todo, error)
	Update(ctx context.Context, t todo.Todo) (todo.Todo, error)
}

// TodoService provides the todo use cases.
type TodoService struct {
	repo TodoRepository
}

// NewTodoService returns a TodoService that stores todos in repo.
func NewTodoService(repo TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

// List returns all todos, newest first.
func (s *TodoService) List(ctx context.Context) ([]todo.Todo, error) {
	return s.repo.List(ctx)
}

// Get returns a single todo by ID, or todo.ErrNotFound if it doesn't exist.
func (s *TodoService) Get(ctx context.Context, id int64) (todo.Todo, error) {
	return s.repo.Get(ctx, id)
}

// Create validates the inputs via the domain and persists a new todo.
func (s *TodoService) Create(ctx context.Context, title string, description *string, dueDate *time.Time) (todo.Todo, error) {
	t, err := todo.New(title, description, dueDate)
	if err != nil {
		return todo.Todo{}, err
	}
	return s.repo.Create(ctx, t)
}

// Update applies p to the todo with the given ID and saves it.
// It returns todo.ErrNotFound if the todo doesn't exist.
func (s *TodoService) Update(ctx context.Context, id int64, p todo.Patch) (todo.Todo, error) {
	current, err := s.repo.Get(ctx, id)
	if err != nil {
		return todo.Todo{}, err
	}
	updated, err := current.Apply(p)
	if err != nil {
		return todo.Todo{}, err
	}
	// Get and Update don't share a transaction, so the last of two concurrent updates wins.
	return s.repo.Update(ctx, updated)
}
