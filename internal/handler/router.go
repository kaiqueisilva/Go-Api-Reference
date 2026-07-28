package handler

import (
	"log/slog"
	"net/http"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/kaiqueisilva/Go-Api-Reference/internal/platform/metrics"
	"github.com/kaiqueisilva/Go-Api-Reference/internal/task"
)

// NewRouter builds the complete HTTP handler for the API: routes, wrapped
// in the standard middleware chain (panic recovery, request ID, logging,
// metrics), applied outermost-first so a panic anywhere downstream is still
// recorded with a request ID and a metric before the connection closes.
func NewRouter(logger *slog.Logger, taskService *task.Service, m *metrics.Metrics) http.Handler {
	mux := http.NewServeMux()

	health := NewHealthHandler(logger)
	mux.HandleFunc("GET /healthz", health.Healthz)
	mux.HandleFunc("GET /readyz", health.Readyz)
	mux.Handle("GET /metrics", promhttp.Handler())

	tasks := NewTaskHandler(taskService, logger)
	mux.HandleFunc("GET /api/v1/tasks", tasks.List)
	mux.HandleFunc("POST /api/v1/tasks", tasks.Create)
	mux.HandleFunc("GET /api/v1/tasks/{id}", tasks.Get)
	mux.HandleFunc("PUT /api/v1/tasks/{id}", tasks.Update)
	mux.HandleFunc("DELETE /api/v1/tasks/{id}", tasks.Delete)

	var h http.Handler = mux
	h = RequestLogger(logger)(h)
	h = m.Middleware(h)
	h = RequestID(h)
	h = Recover(logger)(h)

	return h
}
