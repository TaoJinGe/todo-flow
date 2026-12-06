package memory

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

// CreateUser stores a new account, rejecting duplicate emails.
func (s *Store) CreateUser(_ context.Context, email, passwordHash string) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	normalized := strings.ToLower(strings.TrimSpace(email))
	if _, exists := s.userIDByEmail[normalized]; exists {
		return model.User{}, store.ErrDuplicate
	}
	user := model.User{
		ID:           uuid.New(),
		Email:        normalized,
		PasswordHash: passwordHash,
		CreatedAt:    s.now().UTC(),
	}
	s.usersByID[user.ID] = user
	s.userIDByEmail[normalized] = user.ID
	return user, nil
}

// UserByEmail loads an account by case-insensitive email.
func (s *Store) UserByEmail(_ context.Context, email string) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id, ok := s.userIDByEmail[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return model.User{}, store.ErrNotFound
	}
	return s.usersByID[id], nil
}

// UserByID loads an account by ID.
func (s *Store) UserByID(_ context.Context, id uuid.UUID) (model.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.usersByID[id]
	if !ok {
		return model.User{}, store.ErrNotFound
	}
	return user, nil
}
