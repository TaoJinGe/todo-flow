// Package store defines the persistence interfaces used by the service layer.
// The PostgreSQL implementation lives in store/postgres; store/memory is an
// in-memory implementation used by handler tests.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
)

var (
	// ErrNotFound means the requested row does not exist for the given user.
	ErrNotFound = errors.New("not found")
	// ErrDuplicate means a unique constraint (for example email) was violated.
	ErrDuplicate = errors.New("duplicate")
	// ErrQuotaExceeded means the user's synced entity quota would be exceeded.
	ErrQuotaExceeded = errors.New("sync entity quota exceeded")
)

// MaxEntitiesPerUser bounds per-user synced entity growth (snapshots + tombstones).
var MaxEntitiesPerUser = 100000

// UserRepository is the account persistence boundary.
type UserRepository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (model.User, error)
	UserByEmail(ctx context.Context, email string) (model.User, error)
	UserByID(ctx context.Context, id uuid.UUID) (model.User, error)
}

// DeviceRepository is the device persistence boundary.
type DeviceRepository interface {
	CreateDevice(ctx context.Context, userID uuid.UUID, name, platform string) (model.Device, error)
	DeviceByID(ctx context.Context, id uuid.UUID) (model.Device, error)
	ListDevices(ctx context.Context, userID uuid.UUID) ([]model.Device, error)
	RevokeDevice(ctx context.Context, userID, deviceID uuid.UUID) error
	TouchDevice(ctx context.Context, deviceID uuid.UUID) error
	// RotateTokenVersion increments the device token version only when it still
	// equals expected, returning the new version and whether rotation happened.
	RotateTokenVersion(ctx context.Context, userID, deviceID uuid.UUID, expected int) (int, bool, error)
}

// AuthGuardRepository tracks failed logins and temporary account locks.
type AuthGuardRepository interface {
	LoginLock(ctx context.Context, email string) (time.Time, error)
	RecordLoginFailure(ctx context.Context, email string) (int, time.Time, error)
	ClearLoginFailures(ctx context.Context, email string) error
}

// SyncRepository atomically applies pushes and reads incremental pulls.
type SyncRepository interface {
	Push(ctx context.Context, userID uuid.UUID, mutations []model.Mutation) ([]model.PushResult, error)
	Pull(ctx context.Context, userID uuid.UUID, since int64, limit int) ([]model.Change, bool, error)
}
