package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-starter/internal/config"
	"go-starter/internal/database"
	"go-starter/internal/server"
)

// @title           Go Starter API
// @version         1.0
// @description     A production-ready Go API starter template.

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	if err := run(); err != nil {
		slog.Error("application.lifecycle_failed", slog.Any("error", err))
		os.Exit(1)
	}
}

func run() error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Setup logging
	setupLogger(cfg.LogLevel)

	slog.Info("application.lifecycle_started",
		slog.String("app", cfg.AppName),
		slog.String("version", cfg.Version),
		slog.String("environment", cfg.Environment),
	)

	// Connect to database
	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	slog.Info("database.connection_initialized")

	// Create and start server
	srv := server.New(cfg, db)
	httpServer := srv.HTTPServer()

	// Channel for shutdown signals
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Channel for server errors
	serverErrors := make(chan error, 1)

	// Start server in goroutine
	go func() {
		slog.Info("server.started",
			slog.String("addr", httpServer.Addr),
			slog.String("swagger", "http://localhost"+httpServer.Addr+"/swagger/index.html"),
		)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serverErrors <- err
		}
	}()

	// Block until signal or error
	select {
	case err := <-serverErrors:
		return err

	case sig := <-shutdown:
		slog.Info("application.shutdown_started", slog.String("signal", sig.String()))

		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := httpServer.Shutdown(ctx); err != nil {
			slog.Error("application.shutdown_failed", slog.Any("error", err))
			if closeErr := httpServer.Close(); closeErr != nil {
				return closeErr
			}
			return err
		}
	}

	slog.Info("application.lifecycle_completed")
	return nil
}

func setupLogger(level slog.Level) {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	})
	slog.SetDefault(slog.New(handler))
}
