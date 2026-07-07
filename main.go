// Command crud-em-memoria starts the in-memory user CRUD HTTP server.
package main

import (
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

	// Dependencies: in-memory store injected into the handler (no globals).
	store := user.NewStore()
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
