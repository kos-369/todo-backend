package repository_test

import (
	"errors"
	"testing"
	"time"

	"github.com/kos-369/todo-backend/internal/repository"
	"github.com/kos-369/todo-backend/internal/testdb"
	"github.com/kos-369/todo-backend/internal/todo"
)

func TestTodoRepositoryList(t *testing.T) {
	db := testdb.New(t)
	repo := repository.NewTodoRepository(db)
	ctx := t.Context()

	got, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || len(got) != 0 {
		t.Fatalf("empty table: got %#v, want an empty non-nil slice", got)
	}

	// Set created_at explicitly so the expected order doesn't depend on timing.
	_, err = db.ExecContext(ctx, `
		INSERT INTO todos (title, description, due_date, created_at) VALUES
		('old', NULL, NULL, '2026-01-01 00:00:00'),
		('new', 'memo', '2026-12-31', '2026-01-02 00:00:00')`)
	if err != nil {
		t.Fatal(err)
	}

	got, err = repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d todos, want 2", len(got))
	}
	newer, older := got[0], got[1]
	if newer.Title != "new" || older.Title != "old" {
		t.Fatalf("order: got %q, %q; want new, old", newer.Title, older.Title)
	}

	if newer.Description == nil || *newer.Description != "memo" {
		t.Errorf("description: got %v, want memo", newer.Description)
	}
	wantDue := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	if newer.DueDate == nil || !newer.DueDate.Equal(wantDue) {
		t.Errorf("due date: got %v, want %v", newer.DueDate, wantDue)
	}
	if older.Description != nil || older.DueDate != nil {
		t.Errorf("NULL columns: got description %v, due date %v; want nil", older.Description, older.DueDate)
	}
}

func TestTodoRepositoryCreate(t *testing.T) {
	db := testdb.New(t)
	repo := repository.NewTodoRepository(db)
	ctx := t.Context()

	memo := "memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	first, err := repo.Create(ctx, todo.Todo{
		Title:       "with details",
		Description: &memo,
		DueDate:     &due,
	})
	if err != nil {
		t.Fatalf("Create(first) error: %v", err)
	}
	if first.ID <= 0 {
		t.Errorf("ID = %d, want > 0", first.ID)
	}
	if first.Title != "with details" {
		t.Errorf("Title = %q, want %q", first.Title, "with details")
	}
	if first.Description == nil || *first.Description != memo {
		t.Errorf("Description = %v, want %q", first.Description, memo)
	}
	if first.DueDate == nil || !first.DueDate.Equal(due) {
		t.Errorf("DueDate = %v, want %v", first.DueDate, due)
	}
	if first.Completed {
		t.Errorf("Completed = true, want false")
	}
	if first.CreatedAt.IsZero() || first.UpdatedAt.IsZero() {
		t.Errorf("timestamps not populated: created=%v updated=%v", first.CreatedAt, first.UpdatedAt)
	}

	second, err := repo.Create(ctx, todo.Todo{Title: "title only"})
	if err != nil {
		t.Fatalf("Create(second) error: %v", err)
	}
	if second.ID <= first.ID {
		t.Errorf("second.ID = %d, want > %d", second.ID, first.ID)
	}
	if second.Description != nil || second.DueDate != nil {
		t.Errorf("NULL columns: got description %v, due date %v; want nil", second.Description, second.DueDate)
	}

	all, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("List() returned %d todos, want 2", len(all))
	}
}

func TestTodoRepositoryGet(t *testing.T) {
	db := testdb.New(t)
	repo := repository.NewTodoRepository(db)
	ctx := t.Context()

	memo := "memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	created, err := repo.Create(ctx, todo.Todo{
		Title:       "buy milk",
		Description: &memo,
		DueDate:     &due,
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := repo.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get(%d) unexpected error: %v", created.ID, err)
	}
	if got.ID != created.ID || got.Title != "buy milk" {
		t.Errorf("Get() = %+v, want ID=%d Title=buy milk", got, created.ID)
	}
	if got.Description == nil || *got.Description != memo {
		t.Errorf("Description = %v, want %q", got.Description, memo)
	}
	if got.DueDate == nil || !got.DueDate.Equal(due) {
		t.Errorf("DueDate = %v, want %v", got.DueDate, due)
	}

	for _, id := range []int64{999999, 0, -1} {
		_, err := repo.Get(ctx, id)
		if !errors.Is(err, todo.ErrNotFound) {
			t.Errorf("Get(%d) err = %v, want %v", id, err, todo.ErrNotFound)
		}
	}
}

func TestTodoRepositoryUpdate(t *testing.T) {
	db := testdb.New(t)
	repo := repository.NewTodoRepository(db)
	ctx := t.Context()

	memo := "memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	created, err := repo.Create(ctx, todo.Todo{Title: "buy milk", Description: &memo, DueDate: &due})
	if err != nil {
		t.Fatal(err)
	}

	// Change every editable field: set a new description and clear the due date.
	newMemo := "new memo"
	want := created
	want.Title = "buy bread"
	want.Description = &newMemo
	want.Completed = true
	want.DueDate = nil

	got, err := repo.Update(ctx, want)
	if err != nil {
		t.Fatalf("Update() unexpected error: %v", err)
	}
	if got.Title != "buy bread" || !got.Completed {
		t.Errorf("Update() = %+v, want Title=buy bread Completed=true", got)
	}
	if got.Description == nil || *got.Description != newMemo {
		t.Errorf("Description = %v, want %q", got.Description, newMemo)
	}
	if got.DueDate != nil {
		t.Errorf("DueDate = %v, want nil", got.DueDate)
	}
	if !got.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("CreatedAt = %v, want unchanged %v", got.CreatedAt, created.CreatedAt)
	}
	if !got.UpdatedAt.After(created.UpdatedAt) {
		t.Errorf("UpdatedAt = %v, want after %v", got.UpdatedAt, created.UpdatedAt)
	}

	// Saving the same values changes no row; it must still succeed.
	if _, err := repo.Update(ctx, got); err != nil {
		t.Errorf("Update() with unchanged values: unexpected error: %v", err)
	}

	for _, id := range []int64{999999, 0, -1} {
		missing := want
		missing.ID = id
		_, err := repo.Update(ctx, missing)
		if !errors.Is(err, todo.ErrNotFound) {
			t.Errorf("Update(ID=%d) err = %v, want %v", id, err, todo.ErrNotFound)
		}
	}
}
