package httpapi_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

func TestPushIdempotencyConflictAndTombstone(t *testing.T) {
	api := newTestAPI(t)
	user := api.register(t, "sync@example.com", "correct-password")
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	first := pushMutationBody{
		MutationID: "m1", Entity: model.EntityTask, EntityID: "task-1", Op: "upsert",
		Payload: payloadAt("one", base), UpdatedAt: base,
	}
	status, response := api.push(t, user.AccessToken, user.DeviceID, []pushMutationBody{first})
	if status != http.StatusOK {
		t.Fatalf("push status = %d", status)
	}
	if len(response.Results) != 1 || response.Results[0].Status != model.StatusApplied {
		t.Fatalf("unexpected first push: %+v", response)
	}
	firstSeq := response.Results[0].Seq
	if firstSeq == 0 || response.Cursor != firstSeq {
		t.Fatalf("first push seq=%d cursor=%d", firstSeq, response.Cursor)
	}

	// Same mutation ID with a different body must not be applied twice.
	replayed := first
	replayed.Payload = payloadAt("changed", base.Add(time.Hour))
	replayed.UpdatedAt = base.Add(time.Hour)
	status, response = api.push(t, user.AccessToken, user.DeviceID, []pushMutationBody{replayed})
	if status != http.StatusOK {
		t.Fatalf("duplicate push status = %d", status)
	}
	if response.Results[0].Status != model.StatusDuplicate || response.Results[0].Seq != firstSeq {
		t.Fatalf("unexpected duplicate result: %+v", response.Results[0])
	}

	// Older snapshot loses and returns the server payload.
	older := pushMutationBody{
		MutationID: "m2", Entity: model.EntityTask, EntityID: "task-1", Op: "upsert",
		Payload: payloadAt("older", base.Add(-time.Hour)), UpdatedAt: base.Add(-time.Hour),
	}
	status, response = api.push(t, user.AccessToken, user.DeviceID, []pushMutationBody{older})
	if status != http.StatusOK {
		t.Fatalf("conflict push status = %d", status)
	}
	conflict := response.Results[0]
	if conflict.Status != model.StatusConflict || conflict.Seq != firstSeq {
		t.Fatalf("unexpected conflict result: %+v", conflict)
	}
	if len(conflict.ServerPayload) == 0 {
		t.Fatal("conflict result must carry serverPayload")
	}

	// A tombstone wins when the timestamp is equal to the live entity.
	tombstone := pushMutationBody{
		MutationID: "m3", Entity: model.EntityTask, EntityID: "task-1", Op: "delete",
		Payload: map[string]any{
			"title": "one", "updatedAt": base.Format(time.RFC3339), "deletedAt": base.Format(time.RFC3339),
		},
		UpdatedAt: base,
	}
	status, response = api.push(t, user.AccessToken, user.DeviceID, []pushMutationBody{tombstone})
	if status != http.StatusOK || response.Results[0].Status != model.StatusApplied {
		t.Fatalf("tombstone push: status=%d results=%+v", status, response.Results)
	}

	// A newer update is accepted after the tombstone.
	newer := pushMutationBody{
		MutationID: "m4", Entity: model.EntityTask, EntityID: "task-1", Op: "upsert",
		Payload: payloadAt("two", base.Add(time.Hour)), UpdatedAt: base.Add(time.Hour),
	}
	status, response = api.push(t, user.AccessToken, user.DeviceID, []pushMutationBody{newer})
	if status != http.StatusOK || response.Results[0].Status != model.StatusApplied {
		t.Fatalf("newer push: status=%d results=%+v", status, response.Results)
	}

	// Pull returns the current server snapshot (upsert semantics), not history.
	status, pulled := api.pull(t, user.AccessToken, "?since=0")
	if status != http.StatusOK {
		t.Fatalf("pull status = %d", status)
	}
	if len(pulled.Changes) != 1 {
		t.Fatalf("pull returned %d changes, want 1", len(pulled.Changes))
	}
	change := pulled.Changes[0]
	if change.Entity != model.EntityTask || change.EntityID != "task-1" || change.Op != "upsert" {
		t.Fatalf("unexpected change: %+v", change)
	}
	body := string(change.Payload)
	if !strings.Contains(body, "two") || strings.Contains(body, "deletedAt") {
		t.Fatalf("server payload should be the newer live entity: %s", change.Payload)
	}
	if pulled.Cursor != change.Seq {
		t.Fatalf("pull cursor = %d, want %d", pulled.Cursor, change.Seq)
	}
}

func TestPushCursorWithMultipleMutations(t *testing.T) {
	api := newTestAPI(t)
	user := api.register(t, "cursor@example.com", "correct-password")
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	mutations := []pushMutationBody{
		{MutationID: "a", Entity: model.EntityTask, EntityID: "t-a", Op: "upsert", Payload: payloadAt("a", base), UpdatedAt: base},
		{MutationID: "b", Entity: model.EntityTask, EntityID: "t-b", Op: "upsert", Payload: payloadAt("b", base.Add(time.Minute)), UpdatedAt: base.Add(time.Minute)},
	}
	status, response := api.push(t, user.AccessToken, user.DeviceID, mutations)
	if status != http.StatusOK {
		t.Fatalf("push status = %d", status)
	}
	if len(response.Results) != 2 || response.Results[0].Status != model.StatusApplied || response.Results[1].Status != model.StatusApplied {
		t.Fatalf("unexpected results: %+v", response.Results)
	}
	maxSeq := response.Results[1].Seq
	if response.Cursor != maxSeq {
		t.Fatalf("cursor = %d, want max seq %d", response.Cursor, maxSeq)
	}
}

func TestPushRejectsInvalidRequests(t *testing.T) {
	api := newTestAPI(t)
	user := api.register(t, "invalid@example.com", "correct-password")
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		deviceID   string
		mutations  []pushMutationBody
		wantStatus int
	}{
		{
			name: "unknown entity",
			mutations: []pushMutationBody{
				{MutationID: "x", Entity: "unknown", EntityID: "1", Op: "upsert", Payload: payloadAt("x", base), UpdatedAt: base},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "device entity is server maintained",
			mutations: []pushMutationBody{
				{MutationID: "x", Entity: model.EntityDevice, EntityID: "1", Op: "upsert", Payload: payloadAt("x", base), UpdatedAt: base},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid op",
			mutations: []pushMutationBody{
				{MutationID: "x", Entity: model.EntityTask, EntityID: "1", Op: "move", Payload: payloadAt("x", base), UpdatedAt: base},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "payload is not an object",
			mutations: []pushMutationBody{
				{MutationID: "x", Entity: model.EntityTask, EntityID: "1", Op: "upsert", UpdatedAt: base},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "delete without tombstone",
			mutations: []pushMutationBody{
				{MutationID: "x", Entity: model.EntityTask, EntityID: "1", Op: "delete", Payload: payloadAt("x", base), UpdatedAt: base},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "device mismatch",
			deviceID:   uuid.NewString(),
			mutations:  []pushMutationBody{},
			wantStatus: http.StatusForbidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deviceID := user.DeviceID
			if tt.deviceID != "" {
				deviceID = tt.deviceID
			}
			status, _ := api.push(t, user.AccessToken, deviceID, tt.mutations)
			if status != tt.wantStatus {
				t.Fatalf("status = %d, want %d", status, tt.wantStatus)
			}
		})
	}
}

func TestPushRejectsMoreThan500Mutations(t *testing.T) {
	api := newTestAPI(t)
	user := api.register(t, "bulk@example.com", "correct-password")
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	mutations := make([]pushMutationBody, 501)
	for i := range mutations {
		mutations[i] = pushMutationBody{
			MutationID: fmt.Sprintf("m-%d", i), Entity: model.EntityTask,
			EntityID: fmt.Sprintf("t-%d", i), Op: "upsert",
			Payload: payloadAt("x", base), UpdatedAt: base,
		}
	}
	status, _ := api.push(t, user.AccessToken, user.DeviceID, mutations)
	if status != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", status)
	}
}

func TestPushRejectsFarFutureUpdatedAt(t *testing.T) {
	api := newTestAPI(t)
	user := api.register(t, "future@example.com", "correct-password")
	future := time.Now().UTC().Add(24 * time.Hour)
	mutation := pushMutationBody{
		MutationID: "future", Entity: model.EntityTask, EntityID: "task-future", Op: "upsert",
		Payload: payloadAt("future", future), UpdatedAt: future,
	}
	status, _ := api.push(t, user.AccessToken, user.DeviceID, []pushMutationBody{mutation})
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", status)
	}
}

func TestPushRejectsOversizedPayload(t *testing.T) {
	api := newTestAPI(t)
	user := api.register(t, "payload@example.com", "correct-password")
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	mutation := pushMutationBody{
		MutationID: "big", Entity: model.EntityTask, EntityID: "task-big", Op: "upsert",
		Payload: map[string]any{"title": strings.Repeat("x", 600<<10)}, UpdatedAt: base,
	}
	status, _ := api.push(t, user.AccessToken, user.DeviceID, []pushMutationBody{mutation})
	if status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", status)
	}
}

func TestPushQuotaExceededMapsTo413(t *testing.T) {
	old := store.MaxEntitiesPerUser
	store.MaxEntitiesPerUser = 1
	defer func() { store.MaxEntitiesPerUser = old }()

	api := newTestAPI(t)
	user := api.register(t, "quota@example.com", "correct-password")
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	mutations := []pushMutationBody{
		{MutationID: "q1", Entity: model.EntityTask, EntityID: "t1", Op: "upsert", Payload: payloadAt("one", base), UpdatedAt: base},
		{MutationID: "q2", Entity: model.EntityTask, EntityID: "t2", Op: "upsert", Payload: payloadAt("two", base), UpdatedAt: base},
	}
	status, _ := api.push(t, user.AccessToken, user.DeviceID, mutations)
	if status != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want 413", status)
	}
}
