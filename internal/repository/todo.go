// Package repository stores todos in MySQL.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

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
	params := sqlcgen.CreateTodoParams{
		Title: t.Title,
	}
	if t.Description != nil {
		params.Description = sql.NullString{String: *t.Description, Valid: true}
	}
	if t.DueDate != nil {
		params.DueDate = sql.NullTime{Time: *t.DueDate, Valid: true}
	}
	res, err := r.q.CreateTodo(ctx, params)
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
