package model

import (
	"encoding/json"
	"errors"
)

// ErrInvalidPayload is returned when a mutation payload is not a JSON object
// or carries malformed tombstone metadata.
var ErrInvalidPayload = errors.New("payload must be a JSON object")

// ParsePayloadMeta extracts tombstone metadata from an entity snapshot.
// A non-empty payload.deletedAt marks a tombstone; payload.hard == true
// marks a permanent delete (the server still keeps the tombstone).
func ParsePayloadMeta(raw []byte) (deleted, hard bool, err error) {
	if len(raw) == 0 {
		return false, false, ErrInvalidPayload
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return false, false, ErrInvalidPayload
	}
	if fields == nil {
		return false, false, ErrInvalidPayload
	}
	if value, ok := fields["deletedAt"]; ok {
		var deletedAt *string
		if err := json.Unmarshal(value, &deletedAt); err != nil {
			return false, false, ErrInvalidPayload
		}
		if deletedAt != nil && *deletedAt != "" {
			deleted = true
		}
	}
	if value, ok := fields["hard"]; ok {
		if err := json.Unmarshal(value, &hard); err != nil {
			return false, false, ErrInvalidPayload
		}
	}
	return deleted, hard, nil
}
