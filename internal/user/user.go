// Package user defines the User domain type and the Store abstraction that
// persists users. Two implementations are provided: an in-memory Store backed
// by a map (InMemoryStore) and a PostgreSQL-backed Store (PostgresStore).
package user

import (
	"errors"

	"github.com/google/uuid"
)

// ErrNotFound is returned by store methods when no user matches the given ID.
var ErrNotFound = errors.New("user not found")

// ID is an alias for uuid.UUID, used to make signatures self-documenting.
type ID = uuid.UUID

// User is the resource managed by the API.
type User struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Biography string    `json:"biography"`
}

// Store is the persistence contract the HTTP layer depends on. Keeping this
// interface stable is what lets the storage backend change (from an in-memory
// map to PostgreSQL) without touching a single line of handler code.
type Store interface {
	// FindAll returns every stored user (an empty slice when there are none).
	FindAll() ([]User, error)
	// FindByID returns the user with the given ID or ErrNotFound.
	FindByID(id uuid.UUID) (*User, error)
	// Insert assigns a new ID to u, persists it, and returns the saved user.
	Insert(u User) (*User, error)
	// Update replaces the mutable fields of an existing user, or ErrNotFound.
	Update(id uuid.UUID, updates User) (*User, error)
	// Delete removes the user with the given ID and returns it, or ErrNotFound.
	Delete(id uuid.UUID) (*User, error)
}
