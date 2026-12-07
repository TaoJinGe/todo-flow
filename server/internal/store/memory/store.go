// Package memory provides an in-memory store implementation. It is used by
// HTTP handler tests and mirrors the PostgreSQL semantics (including entity
// sequence numbers and mutation idempotency).
package memory

import (
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

var (
	_ store.UserRepository      = (*Store)(nil)
	_ store.DeviceRepository    = (*Store)(nil)
	_ store.SyncRepository      = (*Store)(nil)
	_ store.AuthGuardRepository = (*Store)(nil)
)

type entityKey struct {
	userID   uuid.UUID
	entity   string
	entityID string
}

type mutationKey struct {
	userID     uuid.UUID
	mutationID string
}

// Store is a concurrency-safe in-memory implementation of all repositories.
type Store struct {
	mu sync.Mutex

	usersByID     map[uuid.UUID]model.User
	userIDByEmail map[string]uuid.UUID
	devices       map[uuid.UUID]model.Device
	loginAttempts map[string]loginAttempt

	entities  map[entityKey]model.Entity
	mutations map[mutationKey]int64
	nextSeq   int64

	now func() time.Time
}

// New creates an empty store.
func New() *Store {
	return &Store{
		usersByID:     make(map[uuid.UUID]model.User),
		userIDByEmail: make(map[string]uuid.UUID),
		devices:       make(map[uuid.UUID]model.Device),
		loginAttempts: make(map[string]loginAttempt),
		entities:      make(map[entityKey]model.Entity),
		mutations:     make(map[mutationKey]int64),
		now:           time.Now,
	}
}
