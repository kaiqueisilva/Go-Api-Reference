package handler

import (
	"log/slog"
	"net/http"
)

// HealthHandler serves the liveness and readiness endpoints consumed by
// the container orchestrator's probes.
type HealthHandler struct {
	logger *slog.Logger
}

// NewHealthHandler returns a HealthHandler.
func NewHealthHandler(logger *slog.Logger) *HealthHandler {
	return &HealthHandler{logger: logger}
}

// Healthz reports liveness: whether the process is running and able to
// serve HTTP at all. It never depends on downstream state, so a slow or
// failing dependency cannot cause the orchestrator to kill a healthy pod.
func (h *HealthHandler) Healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.logger, http.StatusOK, map[string]string{"status": "ok"})
}

// Readyz reports readiness: whether the process is able to serve traffic
// right now. This reference implementation has no external dependencies,
// so it always succeeds; a real service would check its database or other
// downstream connections here.
func (h *HealthHandler) Readyz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, h.logger, http.StatusOK, map[string]string{"status": "ready"})
}
