package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
)

// failingSyncRepo simulates a database outage while carrying a message that
// must never reach the client.
type failingSyncRepo struct{}

func (failingSyncRepo) Push(context.Context, uuid.UUID, []model.Mutation) ([]model.PushResult, error) {
	return nil, errors.New("secret database detail")
}

func (failingSyncRepo) Pull(context.Context, uuid.UUID, int64, int) ([]model.Change, bool, error) {
	return nil, false, errors.New("secret database detail")
}

func TestCORSAllowlist(t *testing.T) {
	api := newTestAPI(t, withCORS("http://localhost:5173"))

	recorder := api.requestWithOrigin(t, http.MethodOptions, "/api/health", "http://localhost:5173")
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d, want 204", recorder.Code)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("allow-origin = %q", got)
	}

	denied := api.requestWithOrigin(t, http.MethodOptions, "/api/health", "https://evil.example.com")
	if denied.Code != http.StatusNoContent {
		t.Fatalf("denied preflight status = %d, want 204", denied.Code)
	}
	if got := denied.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("denied origin received allow-origin %q", got)
	}
}

func TestInternalErrorDoesNotLeakDetails(t *testing.T) {
	api := newTestAPI(t, withSyncRepo(failingSyncRepo{}))
	user := api.register(t, "redaction@example.com", "correct-password")

	recorder := api.request(t, http.MethodGet, "/api/sync/pull?since=0", nil, user.AccessToken)
	wantStatus(t, recorder, http.StatusInternalServerError)
	if strings.Contains(recorder.Body.String(), "secret") {
		t.Fatalf("response leaked internal error details: %s", recorder.Body.String())
	}
}

func TestLoginRateLimit(t *testing.T) {
	api := newTestAPI(t, withLoginLimit(1))
	api.register(t, "limited@example.com", "correct-password")

	first := api.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"email": "limited@example.com", "password": "wrong-password",
		"deviceName": "Desktop", "platform": "windows",
	}, "")
	wantStatus(t, first, http.StatusUnauthorized)

	second := api.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"email": "limited@example.com", "password": "correct-password",
		"deviceName": "Desktop", "platform": "windows",
	}, "")
	wantStatus(t, second, http.StatusTooManyRequests)
	if second.Header().Get("Retry-After") == "" {
		t.Fatal("rate-limited response must include Retry-After")
	}
}

func TestRequestBodyLimit(t *testing.T) {
	api := newTestAPI(t)
	body := `{"email":"` + strings.Repeat("a", 4<<20) + `@example.com","password":"correct-password","deviceName":"Desktop","platform":"windows"}`
	recorder := api.request(t, http.MethodPost, "/api/auth/register", body, "")
	wantStatus(t, recorder, http.StatusRequestEntityTooLarge)
}
