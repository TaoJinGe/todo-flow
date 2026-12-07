// Package model defines the server's domain types shared by stores, services
// and the HTTP layer.
package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// User is an account owned by a person.
type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	CreatedAt    time.Time
}

// Device is a login session target. Tokens carry the device ID and become
// invalid as soon as the device is revoked.
type Device struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Name       string
	Platform   string
	CreatedAt  time.Time
	LastSeenAt time.Time
	Revoked    bool
	// TokenVersion increments on every refresh; older refresh tokens are rejected.
	TokenVersion int
}

// Entity is one server-side synced record.
type Entity struct {
	UserID    uuid.UUID
	Entity    string
	EntityID  string
	Payload   json.RawMessage
	UpdatedAt time.Time
	Deleted   bool
	Seq       int64
}

// Mutation is one client-side change submitted through POST /api/sync/push.
type Mutation struct {
	MutationID string
	Entity     string
	EntityID   string
	Op         string
	Payload    json.RawMessage
	UpdatedAt  time.Time
	Deleted    bool
}

// PushResult is the per-mutation outcome returned to the client.
type PushResult struct {
	MutationID    string          `json:"mutationId"`
	Status        string          `json:"status"`
	Seq           int64           `json:"seq"`
	ServerPayload json.RawMessage `json:"serverPayload,omitempty"`
}

// PushResponse is the POST /api/sync/push response body.
type PushResponse struct {
	Results []PushResult `json:"results"`
	Cursor  int64        `json:"cursor"`
}

// Change is one row returned by POST /api/sync/pull.
type Change struct {
	Seq      int64           `json:"seq"`
	Entity   string          `json:"entity"`
	EntityID string          `json:"entityId"`
	Op       string          `json:"op"`
	Payload  json.RawMessage `json:"payload"`
}

// PullResponse is the GET /api/sync/pull response body.
type PullResponse struct {
	Changes []Change `json:"changes"`
	Cursor  int64    `json:"cursor"`
	HasMore bool     `json:"hasMore"`
}

// Mutation statuses defined by docs/sync-protocol.md.
const (
	StatusApplied   = "applied"
	StatusDuplicate = "duplicate"
	StatusConflict  = "conflict"
)

// Sync entity types defined by docs/sync-protocol.md.
const (
	EntityList         = "list"
	EntityTask         = "task"
	EntityTag          = "tag"
	EntityTaskSection  = "task_section"
	EntityReminder     = "reminder"
	EntityAttachment   = "attachment"
	EntityHabit        = "habit"
	EntityHabitLog     = "habit_log"
	EntityFocusSession = "focus_session"
	EntitySetting      = "setting"
	EntityDevice       = "device"
)

var pushableEntities = map[string]struct{}{
	EntityList:         {},
	EntityTask:         {},
	EntityTag:          {},
	EntityTaskSection:  {},
	EntityReminder:     {},
	EntityAttachment:   {},
	EntityHabit:        {},
	EntityHabitLog:     {},
	EntityFocusSession: {},
	EntitySetting:      {},
}

// IsPushableEntity reports whether the entity type may be pushed by clients.
// "device" is server-maintained and is therefore rejected.
func IsPushableEntity(entity string) bool {
	_, ok := pushableEntities[entity]
	return ok
}

// NormalizeTime converts a timestamp to UTC with microsecond precision so that
// comparisons match PostgreSQL's timestamptz storage precision.
func NormalizeTime(t time.Time) time.Time {
	return t.UTC().Truncate(time.Microsecond)
}
