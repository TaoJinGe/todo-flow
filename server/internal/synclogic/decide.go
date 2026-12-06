// Package synclogic contains the pure conflict-resolution rules from
// docs/sync-protocol.md section 4. It has no database or HTTP dependency so
// the rules can be tested directly.
package synclogic

import "time"

// Action is the outcome of a merge decision.
type Action string

const (
	// Apply means the incoming snapshot must replace the server copy.
	Apply Action = "apply"
	// Conflict means the server copy wins and must be returned to the client.
	Conflict Action = "conflict"
	// Duplicate means the mutation ID was already processed and must be ignored.
	Duplicate Action = "duplicate"
)

// Existing describes the current server-side entity version.
type Existing struct {
	UpdatedAt time.Time
	Deleted   bool
}

// Input describes an incoming mutation.
type Input struct {
	Duplicate bool
	UpdatedAt time.Time
	Deleted   bool
}

// Decide implements the protocol merge rules:
//  1. an already processed mutation is a duplicate;
//  2. a missing entity is inserted;
//  3. a strictly newer updatedAt wins;
//  4. on equal updatedAt a tombstone wins over a live entity;
//  5. every other case is a conflict where the server version is kept.
func Decide(in Input, existing *Existing) Action {
	if in.Duplicate {
		return Duplicate
	}
	if existing == nil {
		return Apply
	}
	if in.UpdatedAt.After(existing.UpdatedAt) {
		return Apply
	}
	if in.UpdatedAt.Equal(existing.UpdatedAt) && in.Deleted && !existing.Deleted {
		return Apply
	}
	return Conflict
}
