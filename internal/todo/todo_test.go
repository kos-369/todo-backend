package todo_test

import (
	"errors"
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
