package task

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestService_Create(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		title   string
		wantErr error
	}{
		"valid title":        {title: "Write tests", wantErr: nil},
		"title with padding": {title: "  Write tests  ", wantErr: nil},
		"empty title":        {title: "", wantErr: ErrInvalidTitle},
		"whitespace only":    {title: "   ", wantErr: ErrInvalidTitle},
		"title too long":     {title: strings.Repeat("a", MaxTitleLength+1), wantErr: ErrTitleTooLong},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			svc := NewService(NewMemory())
			created, err := svc.Create(context.Background(), tc.title)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}

			if created.ID == "" {
				t.Error("Create() did not assign an ID")
			}
			if created.Title != strings.TrimSpace(tc.title) {
				t.Errorf("Create() title = %q, want %q", created.Title, strings.TrimSpace(tc.title))
			}
			if created.Done {
				t.Error("Create() new task should not be done")
			}
			if created.CreatedAt.IsZero() || created.UpdatedAt.IsZero() {
				t.Error("Create() did not set timestamps")
			}
		})
	}
}

func TestService_GetNotFound(t *testing.T) {
	t.Parallel()

	svc := NewService(NewMemory())
	_, err := svc.Get(context.Background(), "does-not-exist")

	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get() error = %v, want %v", err, ErrNotFound)
	}
}

func TestService_List(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := NewService(NewMemory())

	if _, err := svc.Create(ctx, "first"); err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if _, err := svc.Create(ctx, "second"); err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}

	tasks, err := svc.List(ctx)
	if err != nil {
		t.Fatalf("List() unexpected error: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("List() returned %d tasks, want 2", len(tasks))
	}
}

func TestService_Update(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := NewService(NewMemory())

	created, err := svc.Create(ctx, "original")
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}

	updated, err := svc.Update(ctx, created.ID, "updated", true)
	if err != nil {
		t.Fatalf("Update() unexpected error: %v", err)
	}
	if updated.Title != "updated" || !updated.Done {
		t.Errorf("Update() = %+v, want title=updated done=true", updated)
	}
	if !updated.UpdatedAt.After(created.UpdatedAt) && updated.UpdatedAt != created.UpdatedAt {
		t.Errorf("Update() did not advance UpdatedAt")
	}

	if _, err := svc.Update(ctx, "missing", "x", false); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update() on missing task error = %v, want %v", err, ErrNotFound)
	}

	if _, err := svc.Update(ctx, created.ID, "", false); !errors.Is(err, ErrInvalidTitle) {
		t.Errorf("Update() with empty title error = %v, want %v", err, ErrInvalidTitle)
	}
}

func TestService_Delete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	svc := NewService(NewMemory())

	created, err := svc.Create(ctx, "to be deleted")
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() unexpected error: %v", err)
	}

	if _, err := svc.Get(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get() after delete error = %v, want %v", err, ErrNotFound)
	}

	if err := svc.Delete(ctx, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete() of already-deleted task error = %v, want %v", err, ErrNotFound)
	}
}
