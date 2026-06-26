package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ifbest/analytics-panel/backend/internal/config"
	httpapi "github.com/ifbest/analytics-panel/backend/internal/http"
	"github.com/ifbest/analytics-panel/backend/internal/repository/postgres"
	"github.com/ifbest/analytics-panel/backend/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(rootCtx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("connect postgres", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	repository := postgres.NewAnalyticsRepository(pool)
	analyticsService := service.NewAnalyticsService(repository)
	openAPISpec, err := httpapi.LoadOpenAPISpec(cfg.OpenAPISpecPath)
	if err != nil {
		logger.Error("load openapi spec", "error", err)
		os.Exit(1)
	}

	handler := httpapi.NewHandler(analyticsService, pool, logger, cfg.ReadinessTimeout, openAPISpec)
	router, err := httpapi.NewRouter(handler)
	if err != nil {
		logger.Error("create router", "error", err)
		os.Exit(1)
	}

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("api listening", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("serve api", "error", err)
			stop()
		}
	}()

	<-rootCtx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown api", "error", err)
		os.Exit(1)
	}

	logger.Info("api stopped")
}
