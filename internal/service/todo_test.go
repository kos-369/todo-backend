package service_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/kos-369/todo-backend/internal/service"
	"github.com/kos-369/todo-backend/internal/todo"
)

// fakeTodoRepository returns fixed results, standing in for the DB.
type fakeTodoRepository struct {
	todos        []todo.Todo
	todo         todo.Todo
	created      todo.Todo
	err          error
	getID        int64
	createCalled bool
	createArg    todo.Todo
}

func (f fakeTodoRepository) List(context.Context) ([]todo.Todo, error) {
	return f.todos, f.err
}

func (f *fakeTodoRepository) Get(_ context.Context, id int64) (todo.Todo, error) {
	f.getID = id
	return f.todo, f.err
}

func (f *fakeTodoRepository) Create(_ context.Context, t todo.Todo) (todo.Todo, error) {
	f.createCalled = true
	f.createArg = t
	return f.created, f.err
}

func TestTodoServiceList(t *testing.T) {
	t.Run("returns the todos from the repository", func(t *testing.T) {
		want := []todo.Todo{{ID: 2, Title: "new"}, {ID: 1, Title: "old"}}
		svc := service.NewTodoService(&fakeTodoRepository{todos: want})

		got, err := svc.List(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("List() = %+v, want %+v", got, want)
		}
	})

	t.Run("returns the repository error", func(t *testing.T) {
		repoErr := errors.New("connection refused")
		svc := service.NewTodoService(&fakeTodoRepository{err: repoErr})

		_, err := svc.List(t.Context())
		if !errors.Is(err, repoErr) {
			t.Errorf("err = %v, want %v", err, repoErr)
		}
	})
}

func TestTodoServiceCreate(t *testing.T) {
	memo := "memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	t.Run("validates and persists a todo", func(t *testing.T) {
		want := todo.Todo{ID: 1, Title: "buy milk", Description: &memo, DueDate: &due}
		repo := &fakeTodoRepository{created: want}
		svc := service.NewTodoService(repo)

		got, err := svc.Create(t.Context(), "buy milk", &memo, &due)
		if err != nil {
			t.Fatalf("Create() unexpected error: %v", err)
		}
		if !repo.createCalled {
			t.Fatal("repository.Create was not called")
		}
		if repo.createArg.Title != "buy milk" || repo.createArg.Description != &memo || repo.createArg.DueDate != &due {
			t.Errorf("repository.Create arg = %+v", repo.createArg)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Create() = %+v, want %+v", got, want)
		}
	})

	t.Run("rejects invalid title without calling repository", func(t *testing.T) {
		repo := &fakeTodoRepository{}
		svc := service.NewTodoService(repo)

		_, err := svc.Create(t.Context(), "   ", nil, nil)
		if !errors.Is(err, todo.ErrInvalidTitle) {
			t.Errorf("err = %v, want %v", err, todo.ErrInvalidTitle)
		}
		if repo.createCalled {
			t.Error("repository.Create was called despite invalid title")
		}
	})

	t.Run("returns the repository error", func(t *testing.T) {
		repoErr := errors.New("connection refused")
		repo := &fakeTodoRepository{err: repoErr}
		svc := service.NewTodoService(repo)

		_, err := svc.Create(t.Context(), "buy milk", nil, nil)
		if !errors.Is(err, repoErr) {
			t.Errorf("err = %v, want %v", err, repoErr)
		}
	})
}

func TestTodoServiceGet(t *testing.T) {
	t.Run("returns the todo from the repository", func(t *testing.T) {
		want := todo.Todo{ID: 42, Title: "buy milk"}
		repo := &fakeTodoRepository{todo: want}
		svc := service.NewTodoService(repo)

		got, err := svc.Get(t.Context(), 42)
		if err != nil {
			t.Fatalf("Get() unexpected error: %v", err)
		}
		if repo.getID != 42 {
			t.Errorf("repository.Get id = %d, want 42", repo.getID)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Get() = %+v, want %+v", got, want)
		}
	})

	t.Run("returns ErrNotFound when the todo does not exist", func(t *testing.T) {
		svc := service.NewTodoService(&fakeTodoRepository{err: todo.ErrNotFound})

		_, err := svc.Get(t.Context(), 999)
		if !errors.Is(err, todo.ErrNotFound) {
			t.Errorf("err = %v, want %v", err, todo.ErrNotFound)
		}
	})
}
