package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore persists users in a PostgreSQL database. It implements Store
// and needs no mutex: concurrency is handled by the database and the pool.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// compile-time assertion that PostgresStore satisfies the Store interface.
var _ Store = (*PostgresStore)(nil)

// NewPostgresStore builds a PostgresStore backed by the given connection pool.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

// scanner is satisfied by both pgx.Row (QueryRow) and pgx.Rows (Query), letting
// a single helper map a database row onto a User.
type scanner interface {
	Scan(dest ...any) error
}

// scanUser reads one row into a User. The id column is TEXT, so it is scanned
// into a string and parsed back into a uuid.UUID.
func scanUser(s scanner) (*User, error) {
	var (
		u     User
		idStr string
	)
	if err := s.Scan(&idStr, &u.FirstName, &u.LastName, &u.Biography); err != nil {
		return nil, err
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return nil, fmt.Errorf("parsing stored id %q: %w", idStr, err)
	}
	u.ID = id
	return &u, nil
}

// FindAll returns every stored user ordered by id (an empty slice when none).
func (s *PostgresStore) FindAll() ([]User, error) {
	rows, err := s.pool.Query(context.Background(),
		`SELECT id, first_name, last_name, biography FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

// FindByID returns the user with the given ID, or ErrNotFound.
func (s *PostgresStore) FindByID(id uuid.UUID) (*User, error) {
	row := s.pool.QueryRow(context.Background(),
		`SELECT id, first_name, last_name, biography FROM users WHERE id = $1`,
		id.String())

	u, err := scanUser(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// Insert generates a new UUID for u, persists it, and returns the saved user.
func (s *PostgresStore) Insert(u User) (*User, error) {
	u.ID = uuid.New()

	row := s.pool.QueryRow(context.Background(),
		`INSERT INTO users (id, first_name, last_name, biography)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, first_name, last_name, biography`,
		u.ID.String(), u.FirstName, u.LastName, u.Biography)

	return scanUser(row)
}

// Update replaces the mutable fields of an existing user, keeping its ID. It
// returns ErrNotFound when no row matches the given ID.
func (s *PostgresStore) Update(id uuid.UUID, updates User) (*User, error) {
	row := s.pool.QueryRow(context.Background(),
		`UPDATE users
		 SET first_name = $1, last_name = $2, biography = $3
		 WHERE id = $4
		 RETURNING id, first_name, last_name, biography`,
		updates.FirstName, updates.LastName, updates.Biography, id.String())

	u, err := scanUser(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}

// Delete removes the user with the given ID and returns the deleted user, or
// ErrNotFound if no such user exists.
func (s *PostgresStore) Delete(id uuid.UUID) (*User, error) {
	row := s.pool.QueryRow(context.Background(),
		`DELETE FROM users WHERE id = $1
		 RETURNING id, first_name, last_name, biography`,
		id.String())

	u, err := scanUser(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return u, nil
}
