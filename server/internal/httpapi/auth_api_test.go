package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHealthEndpoint(t *testing.T) {
	api := newTestAPI(t)
	recorder := api.request(t, http.MethodGet, "/api/health", nil, "")
	wantStatus(t, recorder, http.StatusOK)
	body := decodeBody[map[string]string](t, recorder)
	if body["status"] != "ok" || body["version"] != "test-version" {
		t.Fatalf("unexpected health body: %v", body)
	}
}

func TestProtectedRoutesRequireAuth(t *testing.T) {
	api := newTestAPI(t)
	routes := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/me", nil},
		{http.MethodGet, "/api/devices", nil},
		{http.MethodDelete, "/api/devices/" + uuid.NewString(), nil},
		{http.MethodPost, "/api/auth/logout", nil},
		{http.MethodPost, "/api/sync/push", map[string]any{"mutations": []any{}}},
		{http.MethodGet, "/api/sync/pull?since=0", nil},
	}
	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			recorder := api.request(t, route.method, route.path, route.body, "")
			wantStatus(t, recorder, http.StatusUnauthorized)

			recorder = api.request(t, route.method, route.path, route.body, "not-a-token")
			wantStatus(t, recorder, http.StatusUnauthorized)
		})
	}
}

func TestRegisterLoginRefreshLogout(t *testing.T) {
	api := newTestAPI(t)
	registered := api.register(t, " Alice@Example.com ", "correct-password")
	if registered.User.Email != "alice@example.com" {
		t.Fatalf("email = %q, want lowercase alice@example.com", registered.User.Email)
	}
	if registered.AccessToken == "" || registered.DeviceID == "" {
		t.Fatalf("register response missing token/device: %+v", registered)
	}
	if registered.RefreshToken != "" {
		t.Fatal("register must not return a refresh token per docs/sync-protocol.md")
	}
	registerBody := api.request(t, http.MethodPost, "/api/auth/register", map[string]any{
		"email": "second@example.com", "password": "correct-password",
		"deviceName": "Desktop", "platform": "windows",
	}, "")
	if strings.Contains(registerBody.Body.String(), "refreshToken") {
		t.Fatal("register response unexpectedly contains refreshToken")
	}

	wrong := api.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"email": "alice@example.com", "password": "wrong-password",
		"deviceName": "Desktop", "platform": "windows",
	}, "")
	wantStatus(t, wrong, http.StatusUnauthorized)

	loggedIn := api.login(t, "alice@example.com", "correct-password")
	if loggedIn.RefreshToken == "" {
		t.Fatal("login must return a refresh token")
	}
	if _, err := uuid.Parse(loggedIn.DeviceID); err != nil {
		t.Fatalf("deviceId is not a UUID: %v", err)
	}

	me := api.request(t, http.MethodGet, "/api/me", nil, loggedIn.AccessToken)
	wantStatus(t, me, http.StatusOK)
	account := decodeBody[map[string]any](t, me)
	if account["email"] != "alice@example.com" {
		t.Fatalf("me.email = %v", account["email"])
	}

	accessAsRefresh := api.request(t, http.MethodPost, "/api/auth/refresh", map[string]any{
		"refreshToken": loggedIn.AccessToken,
	}, "")
	wantStatus(t, accessAsRefresh, http.StatusUnauthorized)

	refreshedRecorder := api.request(t, http.MethodPost, "/api/auth/refresh", map[string]any{
		"refreshToken": loggedIn.RefreshToken,
	}, "")
	wantStatus(t, refreshedRecorder, http.StatusOK)
	refreshed := decodeBody[authAPIResponse](t, refreshedRecorder)
	if refreshed.AccessToken == "" || refreshed.RefreshToken == "" {
		t.Fatalf("refresh response missing tokens: %+v", refreshed)
	}

	// A consumed refresh token must not be replayable.
	replay := api.request(t, http.MethodPost, "/api/auth/refresh", map[string]any{
		"refreshToken": loggedIn.RefreshToken,
	}, "")
	wantStatus(t, replay, http.StatusUnauthorized)

	me = api.request(t, http.MethodGet, "/api/me", nil, refreshed.AccessToken)
	wantStatus(t, me, http.StatusOK)

	logout := api.request(t, http.MethodPost, "/api/auth/logout", nil, refreshed.AccessToken)
	wantStatus(t, logout, http.StatusNoContent)

	// Revocation must invalidate the device's tokens immediately.
	me = api.request(t, http.MethodGet, "/api/me", nil, refreshed.AccessToken)
	wantStatus(t, me, http.StatusUnauthorized)
	logoutAgain := api.request(t, http.MethodPost, "/api/auth/logout", nil, refreshed.AccessToken)
	wantStatus(t, logoutAgain, http.StatusUnauthorized)
}

func TestRegistrationCanBeDisabled(t *testing.T) {
	api := newTestAPI(t, withRegistration(false))
	recorder := api.request(t, http.MethodPost, "/api/auth/register", map[string]any{
		"email": "nobody@example.com", "password": "correct-password",
		"deviceName": "Desktop", "platform": "windows",
	}, "")
	wantStatus(t, recorder, http.StatusForbidden)
}

func TestRegisterValidationAndDuplicateEmail(t *testing.T) {
	api := newTestAPI(t)
	api.register(t, "dup@example.com", "correct-password")

	duplicate := api.request(t, http.MethodPost, "/api/auth/register", map[string]any{
		"email": "DUP@example.com", "password": "correct-password",
		"deviceName": "Desktop", "platform": "windows",
	}, "")
	wantStatus(t, duplicate, http.StatusConflict)

	shortPassword := api.request(t, http.MethodPost, "/api/auth/register", map[string]any{
		"email": "short@example.com", "password": "short",
		"deviceName": "Desktop", "platform": "windows",
	}, "")
	wantStatus(t, shortPassword, http.StatusBadRequest)

	badEmail := api.request(t, http.MethodPost, "/api/auth/register", map[string]any{
		"email": "not-an-email", "password": "correct-password",
		"deviceName": "Desktop", "platform": "windows",
	}, "")
	wantStatus(t, badEmail, http.StatusBadRequest)

	missingDevice := api.request(t, http.MethodPost, "/api/auth/register", map[string]any{
		"email": "nodevice@example.com", "password": "correct-password",
	}, "")
	wantStatus(t, missingDevice, http.StatusBadRequest)
}

func TestDeviceIsolationAndRevocation(t *testing.T) {
	api := newTestAPI(t)
	alice := api.register(t, "alice@example.com", "correct-password")
	bob := api.register(t, "bob@example.com", "correct-password")

	listRecorder := api.request(t, http.MethodGet, "/api/devices", nil, alice.AccessToken)
	wantStatus(t, listRecorder, http.StatusOK)
	listBody := listRecorder.Body.String()
	if !strings.Contains(listBody, alice.DeviceID) {
		t.Fatalf("device list does not contain the caller device: %s", listBody)
	}
	if strings.Contains(listBody, bob.DeviceID) {
		t.Fatal("device list leaks another user's device")
	}
	if strings.Contains(strings.ToLower(listBody), "token") {
		t.Fatalf("device list contains sensitive token fields: %s", listBody)
	}

	foreignDelete := api.request(t, http.MethodDelete, "/api/devices/"+bob.DeviceID, nil, alice.AccessToken)
	wantStatus(t, foreignDelete, http.StatusNotFound)
	bobMe := api.request(t, http.MethodGet, "/api/me", nil, bob.AccessToken)
	wantStatus(t, bobMe, http.StatusOK)

	ownDelete := api.request(t, http.MethodDelete, "/api/devices/"+bob.DeviceID, nil, bob.AccessToken)
	wantStatus(t, ownDelete, http.StatusNoContent)
	bobMe = api.request(t, http.MethodGet, "/api/me", nil, bob.AccessToken)
	wantStatus(t, bobMe, http.StatusUnauthorized)

	invalidID := api.request(t, http.MethodDelete, "/api/devices/not-a-uuid", nil, alice.AccessToken)
	wantStatus(t, invalidID, http.StatusBadRequest)

	// Every device record carries these fields; ensure timestamps round-trip.
	devices := decodeBody[struct {
		Devices []struct {
			ID        string    `json:"id"`
			Revoked   bool      `json:"revoked"`
			CreatedAt time.Time `json:"createdAt"`
		} `json:"devices"`
	}](t, listRecorder)
	if len(devices.Devices) != 1 || devices.Devices[0].CreatedAt.IsZero() {
		t.Fatalf("unexpected device payload: %+v", devices)
	}
}

func TestRegisterRateLimit(t *testing.T) {
	api := newTestAPI(t, withRegisterLimit(1))
	api.register(t, "first@example.com", "correct-password")
	recorder := api.request(t, http.MethodPost, "/api/auth/register", map[string]any{
		"email": "second@example.com", "password": "correct-password", "deviceName": "Desktop", "platform": "windows",
	}, "")
	if recorder.Code != http.StatusTooManyRequests {
		t.Fatalf("second register status = %d, want 429", recorder.Code)
	}
}

func TestLoginAccountLockAfterFailures(t *testing.T) {
	api := newTestAPI(t)
	api.register(t, "locked@example.com", "correct-password")
	for i := 0; i < 5; i++ {
		recorder := api.request(t, http.MethodPost, "/api/auth/login", map[string]any{
			"email": "locked@example.com", "password": "wrong-password", "deviceName": "Desktop", "platform": "windows",
		}, "")
		wantStatus(t, recorder, http.StatusUnauthorized)
	}
	locked := api.request(t, http.MethodPost, "/api/auth/login", map[string]any{
		"email": "locked@example.com", "password": "correct-password", "deviceName": "Desktop", "platform": "windows",
	}, "")
	if locked.Code != http.StatusTooManyRequests {
		t.Fatalf("locked login status = %d, want 429", locked.Code)
	}
}
