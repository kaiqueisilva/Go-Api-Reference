// Command api runs the Go-Api-Reference HTTP server.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/kaiqueisilva/Go-Api-Reference/internal/config"
	"github.com/kaiqueisilva/Go-Api-Reference/internal/handler"
	"github.com/kaiqueisilva/Go-Api-Reference/internal/platform/logger"
	"github.com/kaiqueisilva/Go-Api-Reference/internal/platform/metrics"
	"github.com/kaiqueisilva/Go-Api-Reference/internal/server"
	"github.com/kaiqueisilva/Go-Api-Reference/internal/task"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	log := logger.New(cfg.LogLevel)

	store := task.NewMemory()
	taskService := task.NewService(store)

	m := metrics.New(prometheus.DefaultRegisterer)
	router := handler.NewRouter(log, taskService, m)

	srv := server.New(":"+cfg.Port, router, log, cfg.ReadHeaderTimeout, cfg.ShutdownTimeout)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	return srv.Run(ctx)
}
