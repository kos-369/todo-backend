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
	updated      todo.Todo
	updateErr    error // separate from err so Get can succeed while Update fails
	updateCalled bool
	updateArg    todo.Todo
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

func (f *fakeTodoRepository) Update(_ context.Context, t todo.Todo) (todo.Todo, error) {
	f.updateCalled = true
	f.updateArg = t
	return f.updated, f.updateErr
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

func TestTodoServiceUpdate(t *testing.T) {
	memo := "memo"
	stored := todo.Todo{ID: 42, Title: "buy milk", Description: &memo}
	complete := todo.Patch{Completed: todo.Change[bool]{Set: true, Value: true}}

	t.Run("applies the patch and saves the todo", func(t *testing.T) {
		wantArg := todo.Todo{ID: 42, Title: "buy milk", Description: &memo, Completed: true}
		// UpdatedAt is set by the DB, so it tells the saved todo from the one passed to repository.Update.
		want := wantArg
		want.UpdatedAt = time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
		repo := &fakeTodoRepository{todo: stored, updated: want}
		svc := service.NewTodoService(repo)

		got, err := svc.Update(t.Context(), 42, complete)
		if err != nil {
			t.Fatalf("Update() unexpected error: %v", err)
		}
		if repo.getID != 42 {
			t.Errorf("repository.Get id = %d, want 42", repo.getID)
		}
		if !reflect.DeepEqual(repo.updateArg, wantArg) {
			t.Errorf("repository.Update arg = %+v, want %+v", repo.updateArg, wantArg)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Update() = %+v, want %+v", got, want)
		}
	})

	t.Run("returns ErrNotFound without saving when the todo does not exist", func(t *testing.T) {
		repo := &fakeTodoRepository{err: todo.ErrNotFound}
		svc := service.NewTodoService(repo)

		_, err := svc.Update(t.Context(), 999, complete)
		if !errors.Is(err, todo.ErrNotFound) {
			t.Errorf("err = %v, want %v", err, todo.ErrNotFound)
		}
		if repo.updateCalled {
			t.Error("repository.Update was called despite the missing todo")
		}
	})

	t.Run("rejects invalid title without saving", func(t *testing.T) {
		repo := &fakeTodoRepository{todo: stored}
		svc := service.NewTodoService(repo)

		_, err := svc.Update(t.Context(), 42, todo.Patch{Title: todo.Change[string]{Set: true, Value: "   "}})
		if !errors.Is(err, todo.ErrInvalidTitle) {
			t.Errorf("err = %v, want %v", err, todo.ErrInvalidTitle)
		}
		if repo.updateCalled {
			t.Error("repository.Update was called despite invalid title")
		}
	})

	t.Run("returns the error from saving", func(t *testing.T) {
		repoErr := errors.New("connection refused")
		repo := &fakeTodoRepository{todo: stored, updateErr: repoErr}
		svc := service.NewTodoService(repo)

		_, err := svc.Update(t.Context(), 42, complete)
		if !errors.Is(err, repoErr) {
			t.Errorf("err = %v, want %v", err, repoErr)
		}
	})
}
