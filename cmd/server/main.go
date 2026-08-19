package main

import (
	"context"
	"log/slog"
	"modelevidenceops/internal/application"
	"modelevidenceops/internal/config"
	"modelevidenceops/internal/httpapi"
	"modelevidenceops/internal/store"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if dir := filepath.Dir(cfg.DatabaseDSN); dir != "." {
		if err = os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	db, err := store.Open(ctx, cfg.DatabaseDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	service := &application.Service{DB: db, Now: time.Now}
	server := &http.Server{Addr: cfg.Address, Handler: httpapi.New(service, logger).Handler(), ReadHeaderTimeout: 5 * time.Second}
	errors := make(chan error, 1)
	go func() { errors <- server.ListenAndServe() }()
	select {
	case <-ctx.Done():
		shutdown, stop := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer stop()
		return server.Shutdown(shutdown)
	case err := <-errors:
		return err
	}
}
