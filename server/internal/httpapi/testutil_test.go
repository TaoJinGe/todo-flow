package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/TaoJinGe/todo-flow/server/internal/httpapi"
	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/security"
	"github.com/TaoJinGe/todo-flow/server/internal/service"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
	"github.com/TaoJinGe/todo-flow/server/internal/store/memory"
)

// fakeHasher keeps handler tests fast; Argon2id itself is covered by
// security/password_test.go.
type fakeHasher struct{}

func (fakeHasher) Hash(password string) (string, error) { return "fake$" + password, nil }
func (fakeHasher) Verify(password, encoded string) bool { return encoded == "fake$"+password }

type testAPI struct {
	store *memory.Store
	http  http.Handler
}

type testOptions struct {
	allowRegistration bool
	loginLimit        int
	registerLimit     int
	refreshLimit      int
	corsOrigins       []string
	syncRepo          store.SyncRepository
}

func newTestAPI(t *testing.T, opts ...func(*testOptions)) *testAPI {
	t.Helper()
	options := testOptions{allowRegistration: true, loginLimit: 10, registerLimit: 1000, refreshLimit: 1000}
	for _, opt := range opts {
		opt(&options)
	}

	st := memory.New()
	tokens, err := security.NewTokenManager(strings.Repeat("t", 32), security.AccessTokenTTL, security.RefreshTokenTTL)
	if err != nil {
		t.Fatalf("NewTokenManager() error = %v", err)
	}
	authService := service.NewAuthService(st, st, st, fakeHasher{}, tokens, options.allowRegistration)
	repo := store.SyncRepository(st)
	if options.syncRepo != nil {
		repo = options.syncRepo
	}
	syncService := service.NewSyncService(repo)
	deviceService := service.NewDeviceService(st)
	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))

	router := httpapi.New(httpapi.Deps{
		Version:         "test-version",
		Auth:            authService,
		Sync:            syncService,
		Devices:         deviceService,
		Tokens:          tokens,
		Users:           st,
		DeviceRepo:      st,
		CORSOrigins:     options.corsOrigins,
		LoginLimiter:    security.NewIPLimiter(options.loginLimit, time.Minute),
		RegisterLimiter: security.NewIPLimiter(options.registerLimit, time.Minute),
		RefreshLimiter:  security.NewIPLimiter(options.refreshLimit, time.Minute),
		Logger:          logger,
	})
	return &testAPI{store: st, http: router}
}

func withRegistration(enabled bool) func(*testOptions) {
	return func(options *testOptions) { options.allowRegistration = enabled }
}

func withLoginLimit(limit int) func(*testOptions) {
	return func(options *testOptions) { options.loginLimit = limit }
}

func withRegisterLimit(limit int) func(*testOptions) {
	return func(options *testOptions) { options.registerLimit = limit }
}

func withCORS(origins ...string) func(*testOptions) {
	return func(options *testOptions) { options.corsOrigins = origins }
}

func withSyncRepo(repo store.SyncRepository) func(*testOptions) {
	return func(options *testOptions) { options.syncRepo = repo }
}

func (a *testAPI) requestWithOrigin(t *testing.T, method, path, origin string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	request.Header.Set("Origin", origin)
	request.RemoteAddr = "198.51.100.10:12345"
	recorder := httptest.NewRecorder()
	a.http.ServeHTTP(recorder, request)
	return recorder
}

func (a *testAPI) request(t *testing.T, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	switch value := body.(type) {
	case nil:
	case []byte:
		reader = bytes.NewReader(value)
	case string:
		reader = strings.NewReader(value)
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(encoded)
	}
	request := httptest.NewRequest(method, path, reader)
	request.Header.Set("Content-Type", "application/json")
	request.RemoteAddr = "198.51.100.10:12345"
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	a.http.ServeHTTP(recorder, request)
	return recorder
}

func decodeBody[T any](t *testing.T, recorder *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(recorder.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
	}
	return value
}

func wantStatus(t *testing.T, recorder *httptest.ResponseRecorder, status int) {
	t.Helper()
	if recorder.Code != status {
		t.Fatalf("status = %d, want %d; body = %s", recorder.Code, status, recorder.Body.String())
	}
}

type authAPIResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
	DeviceID string `json:"deviceId"`
}

func (a *testAPI) register(t *testing.T, email, password string) authAPIResponse {
	t.Helper()
	recorder := a.request(t, http.MethodPost, "/api/auth/register", map[string]any{
		"email": email, "password": password, "deviceName": "Desktop", "platform": "windows",
	}, "")
	wantStatus(t, recorder, http.StatusCreated)
	return decodeBody[authAPIResponse](t, recorder)
}

func (a *testAPI) login(t *testing.T, email, password string) authAPIResponse {
	t.Helper()
	recorder := a.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"email": email, "password": password, "deviceName": "Desktop", "platform": "windows",
	}, "")
	wantStatus(t, recorder, http.StatusOK)
	return decodeBody[authAPIResponse](t, recorder)
}

type pushMutationBody struct {
	MutationID string         `json:"mutationId"`
	Entity     string         `json:"entity"`
	EntityID   string         `json:"entityId"`
	Op         string         `json:"op"`
	Payload    map[string]any `json:"payload"`
	UpdatedAt  time.Time      `json:"updatedAt"`
}

func (a *testAPI) push(t *testing.T, token, deviceID string, mutations []pushMutationBody) (int, model.PushResponse) {
	t.Helper()
	recorder := a.request(t, http.MethodPost, "/api/sync/push", map[string]any{
		"deviceId": deviceID, "mutations": mutations,
	}, token)
	if recorder.Code != http.StatusOK {
		return recorder.Code, model.PushResponse{}
	}
	return recorder.Code, decodeBody[model.PushResponse](t, recorder)
}

type pullAPIResponse struct {
	Changes []model.Change `json:"changes"`
	Cursor  int64          `json:"cursor"`
	HasMore bool           `json:"hasMore"`
}

func (a *testAPI) pull(t *testing.T, token, query string) (int, pullAPIResponse) {
	t.Helper()
	recorder := a.request(t, http.MethodGet, "/api/sync/pull"+query, nil, token)
	if recorder.Code != http.StatusOK {
		return recorder.Code, pullAPIResponse{}
	}
	return recorder.Code, decodeBody[pullAPIResponse](t, recorder)
}

func payloadAt(title string, updatedAt time.Time) map[string]any {
	return map[string]any{"title": title, "updatedAt": updatedAt.Format(time.RFC3339)}
}
