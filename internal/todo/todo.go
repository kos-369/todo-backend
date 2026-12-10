// Package todo defines the todo domain model.
package todo

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxTitleLength is the maximum number of Unicode characters allowed in a title.
const MaxTitleLength = 255

// ErrInvalidTitle is returned when a title is empty, whitespace-only, or too long.
var ErrInvalidTitle = errors.New("title must be 1 to 255 characters")

// ErrNotFound is returned when a requested todo does not exist.
var ErrNotFound = errors.New("todo not found")

type Todo struct {
	ID          int64
	Title       string
	Description *string // nil when not set
	Completed   bool
	DueDate     *time.Time // nil when not set; only the date part is used
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// New validates the inputs and returns an unsaved Todo.
// ID, CreatedAt, and UpdatedAt are assigned by the database on save.
func New(title string, description *string, dueDate *time.Time) (Todo, error) {
	if err := ValidateTitle(title); err != nil {
		return Todo{}, err
	}
	return Todo{
		Title:       title,
		Description: description,
		DueDate:     dueDate,
	}, nil
}

func ValidateTitle(title string) error {
	if strings.TrimSpace(title) == "" || utf8.RuneCountInString(title) > MaxTitleLength {
		return ErrInvalidTitle
	}
	return nil
}
