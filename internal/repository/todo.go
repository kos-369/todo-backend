// Package repository stores todos in MySQL.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/kos-369/todo-backend/internal/repository/internal/sqlcgen"
	"github.com/kos-369/todo-backend/internal/todo"
)

// TodoRepository reads and writes todos using the sqlc-generated queries.
type TodoRepository struct {
	q *sqlcgen.Queries
}

func NewTodoRepository(db *sql.DB) *TodoRepository {
	return &TodoRepository{q: sqlcgen.New(db)}
}

// List returns all todos, newest first.
func (r *TodoRepository) List(ctx context.Context) ([]todo.Todo, error) {
	rows, err := r.q.ListTodos(ctx)
	if err != nil {
		return nil, fmt.Errorf("list todos: %w", err)
	}
	// Non-nil, so an empty list stays [] rather than null in JSON.
	todos := make([]todo.Todo, 0, len(rows))
	for _, row := range rows {
		todos = append(todos, toTodo(row))
	}
	return todos, nil
}

// Get returns a single todo by ID, or todo.ErrNotFound if it doesn't exist.
func (r *TodoRepository) Get(ctx context.Context, id int64) (todo.Todo, error) {
	if id <= 0 {
		return todo.Todo{}, todo.ErrNotFound
	}
	row, err := r.q.GetTodo(ctx, uint64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return todo.Todo{}, todo.ErrNotFound
	}
	if err != nil {
		return todo.Todo{}, fmt.Errorf("get todo %d: %w", id, err)
	}
	return toTodo(row), nil
}

// Create inserts a new todo and returns it with the DB-assigned fields populated.
func (r *TodoRepository) Create(ctx context.Context, t todo.Todo) (todo.Todo, error) {
	res, err := r.q.CreateTodo(ctx, sqlcgen.CreateTodoParams{
		Title:       t.Title,
		Description: nullString(t.Description),
		DueDate:     nullTime(t.DueDate),
	})
	if err != nil {
		return todo.Todo{}, fmt.Errorf("create todo: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return todo.Todo{}, fmt.Errorf("create todo: last insert id: %w", err)
	}
	row, err := r.q.GetTodo(ctx, uint64(id))
	if err != nil {
		return todo.Todo{}, fmt.Errorf("create todo: get created todo: %w", err)
	}
	return toTodo(row), nil
}

// Update saves the editable fields of t and returns the stored todo,
// or todo.ErrNotFound if it doesn't exist.
func (r *TodoRepository) Update(ctx context.Context, t todo.Todo) (todo.Todo, error) {
	if t.ID <= 0 {
		return todo.Todo{}, todo.ErrNotFound
	}
	err := r.q.UpdateTodo(ctx, sqlcgen.UpdateTodoParams{
		Title:       t.Title,
		Description: nullString(t.Description),
		Completed:   t.Completed,
		DueDate:     nullTime(t.DueDate),
		ID:          uint64(t.ID),
	})
	if err != nil {
		return todo.Todo{}, fmt.Errorf("update todo %d: %w", t.ID, err)
	}
	// Read the row back: it returns the DB-updated updated_at, and tells a missing ID
	// apart from an update that changed nothing (MySQL reports 0 affected rows for both).
	row, err := r.q.GetTodo(ctx, uint64(t.ID))
	if errors.Is(err, sql.ErrNoRows) {
		return todo.Todo{}, todo.ErrNotFound
	}
	if err != nil {
		return todo.Todo{}, fmt.Errorf("update todo %d: get updated todo: %w", t.ID, err)
	}
	return toTodo(row), nil
}

// nullString converts an optional domain value into a nullable column value.
func nullString(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *s, Valid: true}
}

// nullTime converts an optional domain value into a nullable column value.
func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

// toTodo converts a sqlc row into the domain model.
func toTodo(r sqlcgen.Todo) todo.Todo {
	t := todo.Todo{
		ID:        int64(r.ID),
		Title:     r.Title,
		Completed: r.Completed,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
	if r.Description.Valid {
		t.Description = &r.Description.String
	}
	if r.DueDate.Valid {
		t.DueDate = &r.DueDate.Time
	}
	return t
}
