// Package postgres implements the store interfaces with pgx/v5 and PostgreSQL.
package postgres

import "github.com/jackc/pgx/v5/pgxpool"

// Store bundles the PostgreSQL repositories.
type Store struct {
	pool *pgxpool.Pool
}

// New returns a PostgreSQL-backed store.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}
