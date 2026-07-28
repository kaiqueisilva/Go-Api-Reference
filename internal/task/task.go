// Package task implements the task domain: the Task entity, its storage,
// and the business rules for creating and mutating tasks.
package task

import (
	"errors"
	"time"
)

// Task is a single unit of work tracked by the API.
type Task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ErrNotFound is returned when a task with the given ID does not exist.
var ErrNotFound = errors.New("task not found")

// ErrInvalidTitle is returned when a task title fails validation.
var ErrInvalidTitle = errors.New("task title must not be empty")

// MaxTitleLength bounds the size of a task title to keep the in-memory
// store from growing unbounded on malicious or malformed input.
const MaxTitleLength = 200

// ErrTitleTooLong is returned when a task title exceeds MaxTitleLength.
var ErrTitleTooLong = errors.New("task title exceeds maximum length")
