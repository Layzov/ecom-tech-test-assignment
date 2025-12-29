package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ecom-tech-test-assignment/internal/config"
	"ecom-tech-test-assignment/internal/http-server/handlers/tasks/add"
	"ecom-tech-test-assignment/internal/http-server/handlers/tasks/delete"
	"ecom-tech-test-assignment/internal/http-server/handlers/tasks/get"
	getall "ecom-tech-test-assignment/internal/http-server/handlers/tasks/get-all"
	"ecom-tech-test-assignment/internal/http-server/handlers/tasks/put"
	svc "ecom-tech-test-assignment/internal/service"
	"ecom-tech-test-assignment/internal/storage/memory/cache"
	slogpretty "ecom-tech-test-assignment/pkg/handlers/slogPretty"
	h "ecom-tech-test-assignment/pkg/middleware/handler"
	"ecom-tech-test-assignment/pkg/middleware/mwLogger"
	req "ecom-tech-test-assignment/pkg/middleware/requestID"
	"ecom-tech-test-assignment/pkg/sl"
)

const (
	envLocal = "local"
	envDev   = "dev"
	envProd  = "prod"
)

func main() {
	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)

	log.Info("Starting API", slog.String("env", cfg.Env))
	log.Debug("Debug messages are enabled")

	readTimeout, err := time.ParseDuration(cfg.HTTPServer.Timeout)
	if err != nil {
		log.Error("Invalid read timeout", sl.Err(err))
		os.Exit(1)
	}

	writeTimeout, err := time.ParseDuration(cfg.HTTPServer.Timeout)
	if err != nil {
		log.Error("Invalid write timeout", sl.Err(err))
		os.Exit(1)
	}

	idleTimeout, err := time.ParseDuration(cfg.HTTPServer.IdleTimeout)
	if err != nil {
		log.Error("Invalid idle timeout", sl.Err(err))
		os.Exit(1)
	}

	shutdownTimeout, err := time.ParseDuration(cfg.HTTPServer.ShutdownTimeout)
	if err != nil {
		log.Error("Invalid shutdown timeout", sl.Err(err))
		os.Exit(1)
	}

	taskStorage, err := cache.NewInMemoryCache(16)
	if err != nil {
		log.Error("Failed to init task cache", sl.Err(err))
		os.Exit(1)
	}
	taskService := svc.NewTaskService(taskStorage)

	mux := http.NewServeMux()

	mux.Handle("/todos/add", h.MethodOnly(http.MethodPost, add.New(log, taskService)))
	mux.Handle("/todos/get/{task_id}", h.MethodOnly(http.MethodGet, get.New(log, taskService)))
	mux.Handle("/todos/delete/{task_id}", h.MethodOnly(http.MethodDelete, delete.New(log, taskService)))
	mux.Handle("/todos/get", h.MethodOnly(http.MethodGet, getall.New(log, taskService)))
	mux.Handle("/todos/put/{task_id}", h.MethodOnly(http.MethodPut, put.New(log, taskService)))

	globalHandler := h.Chain(mux,
		h.Recoverer(log),
		h.CORS,
		h.URLFormat,
		mwLogger.New(log),
		req.RequestID,
	)

	serv := &http.Server{
		Addr:         cfg.HTTPServer.Address,
		Handler:      globalHandler,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
	}

	serverErrCh := make(chan error, 1)

	go func() {
		log.Info("Starting HTTP server", slog.String("addr", cfg.HTTPServer.Address))
		if err := serv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrCh <- err
		} else {
			serverErrCh <- nil
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-sigCh:
		log.Info("Received shutdown signal", slog.String("signal", sig.String()))
	case err := <-serverErrCh:
		if err != nil {
			log.Error("HTTP server stopped unexpectedly", sl.Err(err))
		} else {
			log.Info("HTTP server stopped gracefully")
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	log.Info("Shutting down HTTP server", slog.String("timeout", shutdownTimeout.String()))

	if err := serv.Shutdown(ctx); err != nil {
		log.Error("Server shutdown failed", sl.Err(err))
	} else {
		log.Info("Server shutdown complete")
	}

	log.Info("Shutdown finished, server stopped")
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger
	switch env {
	case envLocal:
		log = setupPrettySlog()
	case envDev:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log
}

func setupPrettySlog() *slog.Logger {
	opts := slogpretty.PrettyHandlerOptions{
		SlogOpts: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handler := opts.NewPrettyHandler(os.Stdout)

	return slog.New(handler)
}
