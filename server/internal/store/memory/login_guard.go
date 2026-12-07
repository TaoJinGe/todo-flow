package memory

import (
	"context"
	"time"

	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

type loginAttempt struct {
	failures    int
	lockedUntil time.Time
	updatedAt   time.Time
}

const (
	maxLoginFailures = 5
	loginLockWindow  = 15 * time.Minute
)

// LoginLock returns a future lock time when the account is temporarily locked.
func (s *Store) LoginLock(_ context.Context, email string) (time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	attempt, ok := s.loginAttempts[email]
	if !ok || attempt.lockedUntil.IsZero() {
		return time.Time{}, nil
	}
	if attempt.lockedUntil.After(s.now().UTC()) {
		return attempt.lockedUntil, nil
	}
	return time.Time{}, nil
}

// RecordLoginFailure increments the failure count and locks after the threshold.
func (s *Store) RecordLoginFailure(_ context.Context, email string) (int, time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now().UTC()
	attempt := s.loginAttempts[email]
	attempt.failures++
	attempt.updatedAt = now
	if attempt.failures >= maxLoginFailures {
		attempt.lockedUntil = now.Add(loginLockWindow)
	}
	s.loginAttempts[email] = attempt
	return attempt.failures, attempt.lockedUntil, nil
}

// ClearLoginFailures removes the failure record after a successful login.
func (s *Store) ClearLoginFailures(_ context.Context, email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.loginAttempts, email)
	return nil
}

var _ store.AuthGuardRepository = (*Store)(nil)
