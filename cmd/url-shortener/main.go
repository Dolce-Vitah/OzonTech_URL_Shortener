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

	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/config"
	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/httpapi"
	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/service"
	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/shortcode"
	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/storage/memory"
	"github.com/Dolce-Vitah/OzonTech_URL_Shortener/internal/storage/postgres"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	store, cleanup, err := buildStore(ctx, cfg)
	if err != nil {
		logger.Error("build storage", "error", err)
		os.Exit(1)
	}
	defer cleanup()

	appService := service.New(store, shortcode.NewGenerator(), cfg.MaxAttempts)
	handler := httpapi.NewHandler(appService, cfg.BaseURL)

	server := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      handler.Routes(),
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("http server started", "addr", cfg.HTTPAddr, "storage", cfg.StorageType)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		if err != nil {
			logger.Error("http server failed", "error", err)
			os.Exit(1)
		}
	case <-shutdownCtx.Done():
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	logger.Info("http server stopped")
}

func buildStore(ctx context.Context, cfg config.Config) (service.Store, func(), error) {
	switch cfg.StorageType {
	case "memory":
		return memory.New(), func() {}, nil
	case "postgres":
		connectCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		store, err := postgres.Connect(connectCtx, cfg.PostgresDSN)
		if err != nil {
			return nil, nil, err
		}
		return store, store.Close, nil
	default:
		return nil, nil, errors.New("unsupported storage type")
	}
}
