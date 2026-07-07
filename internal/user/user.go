// Package user defines the User domain type and the in-memory store that holds
// users. There is no database: everything lives in a map guarded by a mutex.
package user

import "github.com/google/uuid"

// ID is an alias for uuid.UUID, used to make signatures self-documenting.
type ID = uuid.UUID

// User is the resource managed by the API.
type User struct {
	ID        uuid.UUID `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Biography string    `json:"biography"`
}
