package sync

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDevicesParsesWrapper(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/devices" || r.Method != http.MethodGet {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer token-1" {
			t.Errorf("missing bearer token")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"devices": []map[string]any{
				{"id": "d1", "name": "PC", "platform": "windows", "revoked": false},
				{"id": "d2", "name": "Laptop", "platform": "darwin", "revoked": true},
			},
		})
	}))
	defer server.Close()
	client := NewClient(server.URL)
	devices, err := client.Devices("token-1")
	if err != nil {
		t.Fatalf("devices: %v", err)
	}
	if len(devices) != 2 || devices[0].Name != "PC" || !devices[1].Revoked {
		t.Fatalf("unexpected devices: %+v", devices)
	}
}

func TestLogoutHitsEndpoint(t *testing.T) {
	called := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/auth/logout" && r.Method == http.MethodPost {
			called = true
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	if err := NewClient(server.URL).Logout("token-2"); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if !called {
		t.Fatal("logout endpoint not called")
	}
}

func TestPushAndPullShapes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/sync/push":
			var req PushRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("decode push: %v", err)
			}
			if len(req.Mutations) != 1 || req.Mutations[0].Entity != "task" {
				t.Errorf("unexpected push payload: %+v", req)
			}
			_ = json.NewEncoder(w).Encode(PushResponse{
				Results: []PushResult{{MutationID: req.Mutations[0].MutationID, Status: "applied", Seq: 10}},
				Cursor:  10,
			})
		case "/api/sync/pull":
			if r.URL.Query().Get("since") != "10" {
				t.Errorf("unexpected since: %s", r.URL.Query().Get("since"))
			}
			_ = json.NewEncoder(w).Encode(PullResponse{
				Changes: []RemoteChange{{Seq: 11, Entity: "task", EntityID: "t1", Op: "upsert", Payload: json.RawMessage(`{"id":"t1"}`)}},
				Cursor:  11,
				HasMore: false,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := NewClient(server.URL)
	push, err := client.Push("token", PushRequest{
		DeviceID: "d1",
		Mutations: []Mutation{{
			MutationID: "m1", Entity: "task", EntityID: "t1", Op: "upsert",
			Payload: json.RawMessage(`{"id":"t1"}`), UpdatedAt: "2026-01-01T00:00:00Z",
		}},
	})
	if err != nil || len(push.Results) != 1 || push.Cursor != 10 {
		t.Fatalf("push: %v %+v", err, push)
	}
	pull, err := client.Pull("token", 10, 500)
	if err != nil || len(pull.Changes) != 1 || pull.Cursor != 11 {
		t.Fatalf("pull: %v %+v", err, pull)
	}
}

func TestValidateServerURL(t *testing.T) {
	valid := []string{
		"https://todo.example.com",
		"https://todo.example.com/",
		"http://127.0.0.1:8080",
		"http://localhost:8080",
	}
	for _, raw := range valid {
		if err := ValidateServerURL(raw); err != nil {
			t.Fatalf("expected valid %q: %v", raw, err)
		}
	}
	invalid := []string{
		"http://example.com",
		"ftp://example.com",
		"", "not-a-url",
		"https://user:pass@example.com",
		"https://example.com/?token=x",
	}
	for _, raw := range invalid {
		if err := ValidateServerURL(raw); err == nil {
			t.Fatalf("expected invalid %q", raw)
		}
	}
}
