// Command crud-em-memoria starts the user CRUD HTTP server backed by PostgreSQL.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/msixel/crud-em-memoria/internal/handler"
	"github.com/msixel/crud-em-memoria/internal/user"
)

const port = 8080

func main() {
	// Structured JSON logging to stderr.
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	slog.SetDefault(logger)

	// Database configuration read entirely from environment variables, with
	// sensible defaults matching docker-compose.yml / .env.example.
	cfg := user.Config{
		Host:     getenv("DB_HOST", "localhost"),
		Port:     getenv("DB_PORT", "5432"),
		User:     getenv("DB_USER", "crud_user"),
		Password: getenv("DB_PASSWORD", "crud_pass"),
		Name:     getenv("DB_NAME", "crud_db"),
	}

	// Open the connection pool, ping, and create the schema.
	ctx := context.Background()
	pool, err := user.Connect(ctx, cfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("connected to database", "host", cfg.Host, "db", cfg.Name)

	// Dependencies: PostgreSQL-backed store injected into the handler.
	store := user.NewPostgresStore(pool)
	userHandler := handler.NewUserHandler(store)

	// Router with logging and panic-recovery middleware.
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	userHandler.RegisterRoutes(r)

	addr := fmt.Sprintf(":%d", port)
	slog.Info("server started", "port", port)
	if err := http.ListenAndServe(addr, r); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

// getenv returns the value of the environment variable key, or fallback when
// it is unset or empty.
func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
