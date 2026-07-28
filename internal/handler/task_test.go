package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kaiqueisilva/Go-Api-Reference/internal/task"
)

func TestTaskLifecycle(t *testing.T) {
	t.Parallel()

	router := newTestRouter(t)

	// Create.
	created := postTask(t, router, `{"title":"write portfolio README"}`, http.StatusCreated)
	if created.ID == "" {
		t.Fatal("create response missing id")
	}
	if created.Title != "write portfolio README" {
		t.Fatalf("create title = %q", created.Title)
	}

	// Get.
	got := getTask(t, router, created.ID, http.StatusOK)
	if got.ID != created.ID {
		t.Fatalf("get id = %q, want %q", got.ID, created.ID)
	}

	// List.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d, want %d", rec.Code, http.StatusOK)
	}
	var list []task.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decoding list response: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("list length = %d, want 1", len(list))
	}

	// Update.
	body := bytes.NewBufferString(`{"title":"write portfolio README","done":true}`)
	req = httptest.NewRequest(http.MethodPut, "/api/v1/tasks/"+created.ID, body)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d, want %d", rec.Code, http.StatusOK)
	}
	var updated task.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decoding update response: %v", err)
	}
	if !updated.Done {
		t.Fatal("update did not persist done=true")
	}

	// Delete.
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/tasks/"+created.ID, nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	// Get after delete.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+created.ID, nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestTaskCreate_InvalidBody(t *testing.T) {
	t.Parallel()

	router := newTestRouter(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewBufferString(`not json`))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestTaskCreate_EmptyTitle(t *testing.T) {
	t.Parallel()

	router := newTestRouter(t)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewBufferString(`{"title":""}`))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnprocessableEntity)
	}
}

func TestTaskGet_NotFound(t *testing.T) {
	t.Parallel()

	router := newTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/does-not-exist", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func postTask(t *testing.T, router http.Handler, body string, wantStatus int) task.Task {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != wantStatus {
		t.Fatalf("POST /api/v1/tasks status = %d, want %d, body = %s", rec.Code, wantStatus, rec.Body.String())
	}

	var got task.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding create response: %v", err)
	}
	return got
}

func getTask(t *testing.T, router http.Handler, id string, wantStatus int) task.Task {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+id, nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != wantStatus {
		t.Fatalf("GET /api/v1/tasks/%s status = %d, want %d, body = %s", id, rec.Code, wantStatus, rec.Body.String())
	}

	var got task.Task
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decoding get response: %v", err)
	}
	return got
}
