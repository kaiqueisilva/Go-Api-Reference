package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/kaiqueisilva/Go-Api-Reference/internal/task"
)

// TaskHandler exposes the task resource over HTTP.
type TaskHandler struct {
	service *task.Service
	logger  *slog.Logger
}

// NewTaskHandler returns a TaskHandler backed by service.
func NewTaskHandler(service *task.Service, logger *slog.Logger) *TaskHandler {
	return &TaskHandler{service: service, logger: logger}
}

type createTaskRequest struct {
	Title string `json:"title"`
}

type updateTaskRequest struct {
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// List handles GET /api/v1/tasks.
func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.service.List(r.Context())
	if err != nil {
		h.logger.Error("listing tasks", "error", err)
		writeError(w, h.logger, http.StatusInternalServerError, "failed to list tasks")
		return
	}
	writeJSON(w, h.logger, http.StatusOK, tasks)
}

// Create handles POST /api/v1/tasks.
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, h.logger, http.StatusBadRequest, "invalid request body")
		return
	}

	created, err := h.service.Create(r.Context(), req.Title)
	if err != nil {
		h.respondDomainError(w, err)
		return
	}
	writeJSON(w, h.logger, http.StatusCreated, created)
}

// Get handles GET /api/v1/tasks/{id}.
func (h *TaskHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	t, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.respondDomainError(w, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, t)
}

// Update handles PUT /api/v1/tasks/{id}.
func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req updateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, h.logger, http.StatusBadRequest, "invalid request body")
		return
	}

	updated, err := h.service.Update(r.Context(), id, req.Title, req.Done)
	if err != nil {
		h.respondDomainError(w, err)
		return
	}
	writeJSON(w, h.logger, http.StatusOK, updated)
}

// Delete handles DELETE /api/v1/tasks/{id}.
func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.service.Delete(r.Context(), id); err != nil {
		h.respondDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// respondDomainError maps domain errors to the appropriate HTTP status,
// keeping that mapping in one place instead of repeating it per handler.
func (h *TaskHandler) respondDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, task.ErrNotFound):
		writeError(w, h.logger, http.StatusNotFound, err.Error())
	case errors.Is(err, task.ErrInvalidTitle), errors.Is(err, task.ErrTitleTooLong):
		writeError(w, h.logger, http.StatusUnprocessableEntity, err.Error())
	default:
		h.logger.Error("unhandled task error", "error", err)
		writeError(w, h.logger, http.StatusInternalServerError, "internal server error")
	}
}
