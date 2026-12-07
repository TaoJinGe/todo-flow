package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

const (
	maxLoginFailures = 5
	loginLockWindow  = 15 * time.Minute
)

// LoginLock reports an active temporary lock for the email.
func (s *Store) LoginLock(ctx context.Context, email string) (time.Time, error) {
	var locked pgtype.Timestamptz
	err := s.pool.QueryRow(ctx, `SELECT locked_until FROM login_failures WHERE email = $1`, email).Scan(&locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	if locked.Valid && locked.Time.After(time.Now().UTC()) {
		return locked.Time, nil
	}
	return time.Time{}, nil
}

// RecordLoginFailure increments the failure counter and locks after the threshold.
func (s *Store) RecordLoginFailure(ctx context.Context, email string) (int, time.Time, error) {
	var failures int
	var locked pgtype.Timestamptz
	err := s.pool.QueryRow(ctx, `INSERT INTO login_failures(email, failures, locked_until, updated_at)
		VALUES($1, 1, NULL, now())
		ON CONFLICT (email) DO UPDATE SET
			failures = login_failures.failures + 1,
			locked_until = CASE WHEN login_failures.failures + 1 >= $2
				THEN now() + $3::interval ELSE login_failures.locked_until END,
			updated_at = now()
		RETURNING failures, locked_until`,
		email, maxLoginFailures, loginLockWindow.String(),
	).Scan(&failures, &locked)
	if err != nil {
		return 0, time.Time{}, err
	}
	if locked.Valid {
		return failures, locked.Time, nil
	}
	return failures, time.Time{}, nil
}

// ClearLoginFailures removes the failure record after a successful login.
func (s *Store) ClearLoginFailures(ctx context.Context, email string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM login_failures WHERE email = $1`, email)
	return err
}

var _ store.AuthGuardRepository = (*Store)(nil)
