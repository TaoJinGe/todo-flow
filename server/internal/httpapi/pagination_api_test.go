package httpapi_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
)

func TestPullPaginationAndUserIsolation(t *testing.T) {
	api := newTestAPI(t)
	alice := api.register(t, "alice@example.com", "correct-password")
	bob := api.register(t, "bob@example.com", "correct-password")
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	mutations := make([]pushMutationBody, 0, 3)
	for i := 1; i <= 3; i++ {
		mutations = append(mutations, pushMutationBody{
			MutationID: fmt.Sprintf("m%d", i), Entity: model.EntityTask,
			EntityID: fmt.Sprintf("t%d", i), Op: "upsert",
			Payload:   payloadAt(fmt.Sprintf("task-%d", i), base.Add(time.Duration(i)*time.Minute)),
			UpdatedAt: base.Add(time.Duration(i) * time.Minute),
		})
	}
	status, _ := api.push(t, alice.AccessToken, alice.DeviceID, mutations)
	if status != http.StatusOK {
		t.Fatalf("push status = %d", status)
	}

	status, firstPage := api.pull(t, alice.AccessToken, "?since=0&limit=2")
	if status != http.StatusOK {
		t.Fatalf("first pull status = %d", status)
	}
	if len(firstPage.Changes) != 2 || !firstPage.HasMore {
		t.Fatalf("first page = %+v", firstPage)
	}
	if firstPage.Cursor != firstPage.Changes[1].Seq {
		t.Fatalf("first page cursor = %d, want %d", firstPage.Cursor, firstPage.Changes[1].Seq)
	}
	if firstPage.Changes[0].Seq >= firstPage.Changes[1].Seq {
		t.Fatal("changes must be sorted by ascending seq")
	}

	status, secondPage := api.pull(t, alice.AccessToken, fmt.Sprintf("?since=%d&limit=2", firstPage.Cursor))
	if status != http.StatusOK {
		t.Fatalf("second pull status = %d", status)
	}
	if len(secondPage.Changes) != 1 || secondPage.HasMore {
		t.Fatalf("second page = %+v", secondPage)
	}
	if secondPage.Cursor != secondPage.Changes[0].Seq {
		t.Fatalf("second page cursor = %d, want %d", secondPage.Cursor, secondPage.Changes[0].Seq)
	}

	status, empty := api.pull(t, alice.AccessToken, fmt.Sprintf("?since=%d", secondPage.Cursor))
	if status != http.StatusOK || len(empty.Changes) != 0 || empty.HasMore {
		t.Fatalf("tail pull = status %d, body %+v", status, empty)
	}
	if empty.Cursor != secondPage.Cursor {
		t.Fatalf("empty pull cursor = %d, want %d", empty.Cursor, secondPage.Cursor)
	}

	status, bobPage := api.pull(t, bob.AccessToken, "?since=0")
	if status != http.StatusOK || len(bobPage.Changes) != 0 {
		t.Fatalf("bob must not see alice's changes: status %d, body %+v", status, bobPage)
	}

	status, _ = api.pull(t, alice.AccessToken, "?since=not-a-number")
	if status != http.StatusBadRequest {
		t.Fatalf("invalid since status = %d, want 400", status)
	}
	status, _ = api.pull(t, alice.AccessToken, "?limit=0")
	if status != http.StatusBadRequest {
		t.Fatalf("invalid limit status = %d, want 400", status)
	}
	status, _ = api.pull(t, alice.AccessToken, "?limit=5000")
	if status != http.StatusOK {
		t.Fatalf("oversized limit status = %d, want clamped 200", status)
	}
}

func TestMutationIDsAreScopedPerUser(t *testing.T) {
	api := newTestAPI(t)
	alice := api.register(t, "alice@example.com", "correct-password")
	bob := api.register(t, "bob@example.com", "correct-password")
	base := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	mutation := pushMutationBody{
		MutationID: "shared-id", Entity: model.EntityTask, EntityID: "t1", Op: "upsert",
		Payload: payloadAt("alice-task", base), UpdatedAt: base,
	}
	if status, response := api.push(t, alice.AccessToken, alice.DeviceID, []pushMutationBody{mutation}); status != http.StatusOK || response.Results[0].Status != model.StatusApplied {
		t.Fatalf("alice push failed: %d %+v", status, response.Results)
	}

	bobMutation := mutation
	bobMutation.Payload = payloadAt("bob-task", base)
	if status, response := api.push(t, bob.AccessToken, bob.DeviceID, []pushMutationBody{bobMutation}); status != http.StatusOK || response.Results[0].Status != model.StatusApplied {
		t.Fatalf("bob push should apply independently: %d %+v", status, response.Results)
	}
}
