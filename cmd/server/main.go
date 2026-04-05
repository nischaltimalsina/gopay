package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/doqett/go-payment/internal/cache"
	"github.com/doqett/go-payment/internal/common/config"
	"github.com/doqett/go-payment/internal/common/database"
	"github.com/doqett/go-payment/internal/common/server"
	migrate "github.com/doqett/go-payment/migrations"
)

func main() {
	cfg := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	slog.Info("database connected")

	if err := migrate.Run(db); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations applied")

	srv := server.New(cfg, db)

	// Optional Redis cache
	if cfg.RedisURL != "" {
		redisClient, err := cache.New(cfg.RedisURL)
		if err != nil {
			slog.Warn("redis connection failed, running without cache", "error", err.Error())
		} else {
			if err := redisClient.Ping(context.Background()); err != nil {
				slog.Warn("redis ping failed, running without cache", "error", err.Error())
			} else {
				srv.SetCache(redisClient)
				defer redisClient.Close()
				slog.Info("redis connected")
			}
		}
	}

	httpServer := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      srv.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start scheduled background jobs (daily settlement, compliance, fraud detection)
	srv.StartScheduler()

	go func() {
		slog.Info("server starting", "port", cfg.Port)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server")

	// Stop background jobs first
	srv.StopScheduler()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		slog.Error("server forced shutdown", "error", err)
	}

	slog.Info("server stopped")
}
