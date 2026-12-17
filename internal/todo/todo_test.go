package todo_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kos-369/todo-backend/internal/todo"
)

func TestNew(t *testing.T) {
	memo := "memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	t.Run("valid with optional fields", func(t *testing.T) {
		got, err := todo.New("buy milk", &memo, &due)
		if err != nil {
			t.Fatalf("New() unexpected error: %v", err)
		}
		if got.Title != "buy milk" {
			t.Errorf("Title = %q, want %q", got.Title, "buy milk")
		}
		if got.Description == nil || *got.Description != memo {
			t.Errorf("Description = %v, want %q", got.Description, memo)
		}
		if got.DueDate == nil || !got.DueDate.Equal(due) {
			t.Errorf("DueDate = %v, want %v", got.DueDate, due)
		}
		if got.Completed {
			t.Errorf("Completed = true, want false")
		}
	})

	t.Run("valid with 255 multibyte characters", func(t *testing.T) {
		title := strings.Repeat("あ", todo.MaxTitleLength)
		got, err := todo.New(title, nil, nil)
		if err != nil {
			t.Fatalf("New() unexpected error: %v", err)
		}
		if got.Title != title {
			t.Errorf("Title length = %d, want %d", len(got.Title), len(title))
		}
	})

	invalidTitles := []struct {
		name  string
		title string
	}{
		{name: "empty", title: ""},
		{name: "whitespace only", title: " \t\n "},
		{name: "too long ascii", title: strings.Repeat("a", todo.MaxTitleLength+1)},
		{name: "too long multibyte", title: strings.Repeat("あ", todo.MaxTitleLength+1)},
	}
	for _, tt := range invalidTitles {
		t.Run("invalid: "+tt.name, func(t *testing.T) {
			_, err := todo.New(tt.title, nil, nil)
			if !errors.Is(err, todo.ErrInvalidTitle) {
				t.Errorf("err = %v, want %v", err, todo.ErrInvalidTitle)
			}
		})
	}
}

func TestTodoApply(t *testing.T) {
	memo := "memo"
	newMemo := "new memo"
	due := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	newDue := time.Date(2027, 1, 15, 0, 0, 0, 0, time.UTC)
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	orig := todo.Todo{
		ID: 1, Title: "buy milk", Description: &memo, DueDate: &due,
		CreatedAt: created, UpdatedAt: created,
	}
	// changed returns a copy of orig with f applied, to build the expected todo.
	changed := func(f func(*todo.Todo)) todo.Todo {
		t := orig
		f(&t)
		return t
	}

	tests := []struct {
		name  string
		patch todo.Patch
		want  todo.Todo
	}{
		{
			name:  "empty patch",
			patch: todo.Patch{},
			want:  orig,
		},
		{
			name:  "title",
			patch: todo.Patch{Title: todo.Change[string]{Set: true, Value: "buy bread"}},
			want:  changed(func(t *todo.Todo) { t.Title = "buy bread" }),
		},
		{
			name:  "description",
			patch: todo.Patch{Description: todo.Change[*string]{Set: true, Value: &newMemo}},
			want:  changed(func(t *todo.Todo) { t.Description = &newMemo }),
		},
		{
			name:  "clear description",
			patch: todo.Patch{Description: todo.Change[*string]{Set: true, Value: nil}},
			want:  changed(func(t *todo.Todo) { t.Description = nil }),
		},
		{
			name:  "completed",
			patch: todo.Patch{Completed: todo.Change[bool]{Set: true, Value: true}},
			want:  changed(func(t *todo.Todo) { t.Completed = true }),
		},
		{
			name:  "due date",
			patch: todo.Patch{DueDate: todo.Change[*time.Time]{Set: true, Value: &newDue}},
			want:  changed(func(t *todo.Todo) { t.DueDate = &newDue }),
		},
		{
			name:  "clear due date",
			patch: todo.Patch{DueDate: todo.Change[*time.Time]{Set: true, Value: nil}},
			want:  changed(func(t *todo.Todo) { t.DueDate = nil }),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := orig.Apply(tt.patch)
			if err != nil {
				t.Fatalf("Apply() unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Apply() = %+v, want %+v", got, tt.want)
			}
		})
	}

	t.Run("invalid title", func(t *testing.T) {
		_, err := orig.Apply(todo.Patch{Title: todo.Change[string]{Set: true, Value: "   "}})
		if !errors.Is(err, todo.ErrInvalidTitle) {
			t.Errorf("err = %v, want %v", err, todo.ErrInvalidTitle)
		}
	})

	t.Run("does not modify the receiver", func(t *testing.T) {
		// A todo of its own, so changes made by other cases can't hide a failure here.
		td := todo.Todo{ID: 1, Title: "buy milk"}
		if _, err := td.Apply(todo.Patch{Title: todo.Change[string]{Set: true, Value: "buy bread"}}); err != nil {
			t.Fatalf("Apply() unexpected error: %v", err)
		}
		if td.Title != "buy milk" {
			t.Errorf("receiver Title = %q, want %q", td.Title, "buy milk")
		}
	})
}
