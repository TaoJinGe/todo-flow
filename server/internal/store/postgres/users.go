package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

const uniqueViolation = "23505"

// CreateUser inserts a new account. Email uniqueness is enforced by citext.
func (s *Store) CreateUser(ctx context.Context, email, passwordHash string) (model.User, error) {
	id := uuid.New()
	var (
		idText    string
		emailOut  string
		hashOut   string
		createdAt time.Time
	)
	err := s.pool.QueryRow(ctx,
		`INSERT INTO users (id, email, password_hash) VALUES ($1::uuid, $2, $3)
		 RETURNING id::text, email::text, password_hash, created_at`,
		id.String(), email, passwordHash,
	).Scan(&idText, &emailOut, &hashOut, &createdAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return model.User{}, store.ErrDuplicate
		}
		return model.User{}, fmt.Errorf("insert user: %w", err)
	}
	userID, err := uuid.Parse(idText)
	if err != nil {
		return model.User{}, fmt.Errorf("parse user id: %w", err)
	}
	return model.User{ID: userID, Email: emailOut, PasswordHash: hashOut, CreatedAt: createdAt}, nil
}

// UserByEmail loads an account by its case-insensitive email.
func (s *Store) UserByEmail(ctx context.Context, email string) (model.User, error) {
	return s.scanUser(ctx,
		`SELECT id::text, email::text, password_hash, created_at FROM users WHERE email = $1`,
		email)
}

// UserByID loads an account by primary key.
func (s *Store) UserByID(ctx context.Context, id uuid.UUID) (model.User, error) {
	return s.scanUser(ctx,
		`SELECT id::text, email::text, password_hash, created_at FROM users WHERE id = $1::uuid`,
		id.String())
}

func (s *Store) scanUser(ctx context.Context, query string, arg any) (model.User, error) {
	var (
		idText    string
		email     string
		hash      string
		createdAt time.Time
	)
	err := s.pool.QueryRow(ctx, query, arg).Scan(&idText, &email, &hash, &createdAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, store.ErrNotFound
	}
	if err != nil {
		return model.User{}, fmt.Errorf("select user: %w", err)
	}
	userID, err := uuid.Parse(idText)
	if err != nil {
		return model.User{}, fmt.Errorf("parse user id: %w", err)
	}
	return model.User{ID: userID, Email: email, PasswordHash: hash, CreatedAt: createdAt}, nil
}
