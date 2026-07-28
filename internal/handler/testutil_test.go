package handler_test

import (
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/kaiqueisilva/Go-Api-Reference/internal/handler"
	"github.com/kaiqueisilva/Go-Api-Reference/internal/platform/metrics"
	"github.com/kaiqueisilva/Go-Api-Reference/internal/task"
)

// newTestRouter builds a fully wired router against an isolated Prometheus
// registry and an in-memory task store, so each test starts from a clean,
// independent state.
func newTestRouter(t *testing.T) http.Handler {
	t.Helper()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := task.NewService(task.NewMemory())
	m := metrics.New(prometheus.NewRegistry())

	return handler.NewRouter(logger, svc, m)
}
