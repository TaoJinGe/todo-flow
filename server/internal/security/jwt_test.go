package security

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestTokenManagerIssueAndParse(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	manager, err := NewTokenManager(strings.Repeat("k", 32), AccessTokenTTL, RefreshTokenTTL, WithClock(func() time.Time { return now }))
	if err != nil {
		t.Fatalf("NewTokenManager() error = %v", err)
	}
	userID, deviceID := uuid.New(), uuid.New()

	pair, err := manager.Issue(userID, deviceID, 1)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatal("Issue() returned an empty token")
	}

	access, err := manager.Parse(pair.AccessToken, AccessTokenType)
	if err != nil {
		t.Fatalf("Parse(access) error = %v", err)
	}
	if access.UserID != userID || access.DeviceID != deviceID {
		t.Fatalf("claims mismatch: got %+v", access)
	}
	if access.Type != AccessTokenType {
		t.Fatalf("Type = %q, want %q", access.Type, AccessTokenType)
	}
	if got := access.ExpiresAt.Sub(access.IssuedAt); got != AccessTokenTTL {
		t.Fatalf("access lifetime = %v, want %v", got, AccessTokenTTL)
	}

	refresh, err := manager.Parse(pair.RefreshToken, RefreshTokenType)
	if err != nil {
		t.Fatalf("Parse(refresh) error = %v", err)
	}
	if got := refresh.ExpiresAt.Sub(refresh.IssuedAt); got != RefreshTokenTTL {
		t.Fatalf("refresh lifetime = %v, want %v", got, RefreshTokenTTL)
	}

	if _, err := manager.Parse(pair.AccessToken, RefreshTokenType); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("Parse access token as refresh: err = %v, want ErrInvalidToken", err)
	}
	if _, err := manager.Parse(pair.RefreshToken, AccessTokenType); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("Parse refresh token as access: err = %v, want ErrInvalidToken", err)
	}
}

func TestTokenManagerExpiry(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	manager, err := NewTokenManager(strings.Repeat("k", 32), AccessTokenTTL, RefreshTokenTTL, WithClock(func() time.Time { return now }))
	if err != nil {
		t.Fatalf("NewTokenManager() error = %v", err)
	}
	pair, err := manager.Issue(uuid.New(), uuid.New(), 1)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	now = now.Add(AccessTokenTTL + time.Second)
	if _, err := manager.Parse(pair.AccessToken, AccessTokenType); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired access token: err = %v, want ErrInvalidToken", err)
	}
	if _, err := manager.Parse(pair.RefreshToken, RefreshTokenType); err != nil {
		t.Fatalf("refresh token should still be valid: %v", err)
	}

	now = now.Add(RefreshTokenTTL)
	if _, err := manager.Parse(pair.RefreshToken, RefreshTokenType); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired refresh token: err = %v, want ErrInvalidToken", err)
	}
}

func TestTokenManagerRejectsInvalidTokens(t *testing.T) {
	manager, err := NewTokenManager(strings.Repeat("a", 32), AccessTokenTTL, RefreshTokenTTL)
	if err != nil {
		t.Fatalf("NewTokenManager() error = %v", err)
	}
	other, err := NewTokenManager(strings.Repeat("b", 32), AccessTokenTTL, RefreshTokenTTL)
	if err != nil {
		t.Fatalf("NewTokenManager() error = %v", err)
	}
	pair, err := manager.Issue(uuid.New(), uuid.New(), 1)
	if err != nil {
		t.Fatalf("Issue() error = %v", err)
	}

	if _, err := other.Parse(pair.AccessToken, AccessTokenType); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("foreign secret: err = %v, want ErrInvalidToken", err)
	}
	if _, err := manager.Parse(pair.AccessToken+"x", AccessTokenType); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("tampered token: err = %v, want ErrInvalidToken", err)
	}
	if _, err := manager.Parse("not-a-jwt", AccessTokenType); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("malformed token: err = %v, want ErrInvalidToken", err)
	}
	if _, err := manager.Parse("", AccessTokenType); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("empty token: err = %v, want ErrInvalidToken", err)
	}
}

func TestNewTokenManagerRejectsShortSecret(t *testing.T) {
	if _, err := NewTokenManager("too-short", AccessTokenTTL, RefreshTokenTTL); err == nil {
		t.Fatal("NewTokenManager() accepted a short secret")
	}
	if _, err := NewTokenManager(strings.Repeat("a", 32), 0, RefreshTokenTTL); err == nil {
		t.Fatal("NewTokenManager() accepted a zero access TTL")
	}
}
