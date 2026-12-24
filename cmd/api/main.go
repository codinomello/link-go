package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/codinomello/link-go/internal/cache"
	"github.com/codinomello/link-go/internal/config"
	"github.com/codinomello/link-go/internal/database"
	"github.com/codinomello/link-go/internal/handler"
	"github.com/codinomello/link-go/internal/repository"
	"github.com/codinomello/link-go/internal/service"
	"github.com/codinomello/link-go/migrations"
	"github.com/redis/go-redis/v9"
)

func newMux(links *handler.LinkHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("POST /links", links.Create)
	mux.HandleFunc("GET /links/{code}", links.Find)
	mux.HandleFunc("GET /{code}", links.Redirect)
	return mux
}

func readiness(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready\n"))
	}
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg := config.Load()

	startup, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	db, err := database.NewPostgres(startup, cfg)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer db.Close()
	if err := migrations.Up(startup, db); err != nil {
		return fmt.Errorf("migrate postgres: %w", err)
	}
	cancel()
	logger.Info("connected to postgres and applied migrations")

	redisClient := redis.NewClient(&redis.Options{
		Addr:         cfg.RedisAddr,
		DialTimeout:  time.Second,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,
		MaxRetries:   -1,
	})
	defer redisClient.Close()

	repo := repository.NewLinkRepository(db)
	linkService := service.NewLinkService(repo, cache.NewRedis(redisClient), logger)
	mux := newMux(handler.NewLinkHandler(linkService, logger))
	mux.HandleFunc("GET /ready", readiness(db))
	metrics := &handler.Metrics{}
	mux.HandleFunc("GET /metrics", metrics.ServeHTTP)

	server := &http.Server{
		Addr:              net.JoinHostPort("", cfg.Port),
		Handler:           metrics.Observe(mux, logger),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	logger.Info("starting HTTP server", "address", server.Addr)
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
		logger.Info("shutting down HTTP server")
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown HTTP: %w", err)
		}
		return nil
	}
}
