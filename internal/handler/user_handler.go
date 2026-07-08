// Package handler contains the HTTP handlers for the user CRUD endpoints.
package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/msixel/crud-em-memoria/internal/user"
)

// Field length constraints from the challenge specification.
const (
	nameMinLen = 2
	nameMaxLen = 20
	bioMinLen  = 20
	bioMaxLen  = 450
)

// UserHandler wires the HTTP endpoints to an injected user store. It depends on
// the user.Store interface, so the concrete backend (in-memory or PostgreSQL)
// can change without touching this layer.
type UserHandler struct {
	store user.Store
}

// NewUserHandler builds a UserHandler backed by the given store.
func NewUserHandler(store user.Store) *UserHandler {
	return &UserHandler{store: store}
}

// RegisterRoutes mounts the user endpoints onto the given router.
func (h *UserHandler) RegisterRoutes(r chi.Router) {
	r.Route("/api/users", func(r chi.Router) {
		r.Post("/", h.Create)
		r.Get("/", h.List)
		r.Get("/{id}", h.Get)
		r.Put("/{id}", h.Update)
		r.Delete("/{id}", h.Delete)
	})
}

// Create handles POST /api/users.
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	body, err := decodeBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if problem := validate(body); problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}

	created, err := h.store.Insert(body)
	if err != nil {
		slog.Error("failed to insert user", "error", err)
		writeError(w, http.StatusInternalServerError, "could not create the user")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// List handles GET /api/users.
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.store.FindAll()
	if err != nil {
		slog.Error("failed to list users", "error", err)
		writeError(w, http.StatusInternalServerError, "could not list the users")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

// Get handles GET /api/users/{id}.
func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	found, err := h.store.FindByID(id)
	if err != nil {
		h.handleStoreError(w, err, "could not fetch the user")
		return
	}
	writeJSON(w, http.StatusOK, found)
}

// Update handles PUT /api/users/{id}.
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	body, err := decodeBody(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if problem := validate(body); problem != "" {
		writeError(w, http.StatusBadRequest, problem)
		return
	}

	updated, err := h.store.Update(id, body)
	if err != nil {
		h.handleStoreError(w, err, "could not update the user")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// Delete handles DELETE /api/users/{id}.
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	deleted, err := h.store.Delete(id)
	if err != nil {
		h.handleStoreError(w, err, "could not delete the user")
		return
	}
	writeJSON(w, http.StatusOK, deleted)
}

// handleStoreError maps a store error to a 404 (not found) or 500 response.
func (h *UserHandler) handleStoreError(w http.ResponseWriter, err error, genericMsg string) {
	if errors.Is(err, user.ErrNotFound) {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	slog.Error("store operation failed", "error", err)
	writeError(w, http.StatusInternalServerError, genericMsg)
}

// decodeBody reads the request body into a User, rejecting malformed JSON.
func decodeBody(r *http.Request) (user.User, error) {
	var body user.User
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return user.User{}, errors.New("invalid or malformed JSON body")
	}
	return body, nil
}

// validate enforces the presence and length rules for every field, returning
// an empty string when the user is valid or the first problem otherwise.
func validate(u user.User) string {
	if problem := checkLength("first_name", u.FirstName, nameMinLen, nameMaxLen); problem != "" {
		return problem
	}
	if problem := checkLength("last_name", u.LastName, nameMinLen, nameMaxLen); problem != "" {
		return problem
	}
	if problem := checkLength("biography", u.Biography, bioMinLen, bioMaxLen); problem != "" {
		return problem
	}
	return ""
}

// checkLength validates that value (trimmed) has a rune count within [min, max].
func checkLength(field, value string, min, max int) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Sprintf("%s is required", field)
	}
	if length := utf8.RuneCountInString(value); length < min || length > max {
		return fmt.Sprintf("%s must be between %d and %d characters", field, min, max)
	}
	return ""
}

// parseID extracts and validates the {id} path parameter as a UUID. On failure
// it writes a 400 response and returns ok=false.
func parseID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return uuid.Nil, false
	}
	return id, true
}
