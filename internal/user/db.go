package user

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// schema is executed on startup so the application is self-contained: no
// external migration tool is required for this challenge.
const schema = `
CREATE TABLE IF NOT EXISTS users (
    id         TEXT PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name  TEXT NOT NULL,
    biography  TEXT NOT NULL
);`

// Config holds the pieces needed to build a PostgreSQL connection string. It is
// populated from environment variables by the caller (see main.go).
type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
}

// DSN builds a pgx connection string in the form
// "postgres://user:pass@host:port/dbname?sslmode=disable".
func (c Config) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.User, c.Password, c.Host, c.Port, c.Name,
	)
}

// Connect opens a pgxpool connection pool, verifies connectivity with a ping,
// and ensures the users table exists. The returned pool is ready to be injected
// into a PostgresStore and must be closed by the caller with pool.Close().
func Connect(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("creating connection pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("pinging database: %w", err)
	}

	if _, err := pool.Exec(ctx, schema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("creating schema: %w", err)
	}

	return pool, nil
}
