package task

import (
	"context"
	"strings"
	"time"
)

// Service implements the task use cases on top of a Store, keeping
// validation and timestamp handling out of both the storage layer and the
// HTTP handlers.
type Service struct {
	store Store
	now   func() time.Time
}

// NewService returns a Service backed by store.
func NewService(store Store) *Service {
	return &Service{store: store, now: time.Now}
}

// Create validates and persists a new task with the given title.
func (s *Service) Create(ctx context.Context, title string) (Task, error) {
	title = strings.TrimSpace(title)
	if err := validateTitle(title); err != nil {
		return Task{}, err
	}

	now := s.now().UTC()
	return s.store.Create(ctx, Task{
		Title:     title,
		CreatedAt: now,
		UpdatedAt: now,
	})
}

// Get returns the task with the given ID.
func (s *Service) Get(ctx context.Context, id string) (Task, error) {
	return s.store.Get(ctx, id)
}

// List returns all known tasks.
func (s *Service) List(ctx context.Context) ([]Task, error) {
	return s.store.List(ctx)
}

// Update replaces the title and done state of an existing task.
func (s *Service) Update(ctx context.Context, id, title string, done bool) (Task, error) {
	title = strings.TrimSpace(title)
	if err := validateTitle(title); err != nil {
		return Task{}, err
	}

	existing, err := s.store.Get(ctx, id)
	if err != nil {
		return Task{}, err
	}

	existing.Title = title
	existing.Done = done
	existing.UpdatedAt = s.now().UTC()

	return s.store.Update(ctx, existing)
}

// Delete removes the task with the given ID.
func (s *Service) Delete(ctx context.Context, id string) error {
	return s.store.Delete(ctx, id)
}

func validateTitle(title string) error {
	if title == "" {
		return ErrInvalidTitle
	}
	if len(title) > MaxTitleLength {
		return ErrTitleTooLong
	}
	return nil
}
