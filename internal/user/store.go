package user

import (
	"errors"
	"sync"

	"github.com/google/uuid"
)

// ErrNotFound is returned by store methods when no user matches the given ID.
var ErrNotFound = errors.New("user not found")

// Store is an in-memory, concurrency-safe collection of users backed by a map.
type Store struct {
	mu    sync.RWMutex
	users map[uuid.UUID]User
}

// NewStore creates an empty Store ready to use.
func NewStore() *Store {
	return &Store{
		users: make(map[uuid.UUID]User),
	}
}

// FindAll returns every stored user as a slice (never nil).
func (s *Store) FindAll() ([]User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]User, 0, len(s.users))
	for _, u := range s.users {
		users = append(users, u)
	}
	return users, nil
}

// FindByID returns a pointer to the user with the given ID, or ErrNotFound.
func (s *Store) FindByID(id uuid.UUID) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &u, nil
}

// Insert generates a new UUID for u, stores it, and returns the saved user.
func (s *Store) Insert(u User) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	u.ID = uuid.New()
	s.users[u.ID] = u
	return &u, nil
}

// Update replaces the mutable fields of an existing user with those from
// updates, keeping the original ID. It returns ErrNotFound if absent.
func (s *Store) Update(id uuid.UUID, updates User) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	current, ok := s.users[id]
	if !ok {
		return nil, ErrNotFound
	}

	current.FirstName = updates.FirstName
	current.LastName = updates.LastName
	current.Biography = updates.Biography
	s.users[id] = current
	return &current, nil
}

// Delete removes the user with the given ID and returns the deleted user, or
// ErrNotFound if no such user exists.
func (s *Store) Delete(id uuid.UUID) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	u, ok := s.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	delete(s.users, id)
	return &u, nil
}
