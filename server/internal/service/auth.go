package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
	"github.com/TaoJinGe/todo-flow/server/internal/security"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

// Session is the result of a successful register/login/refresh call.
type Session struct {
	User         model.User
	Device       model.Device
	AccessToken  string
	RefreshToken string
}

// AuthService owns registration, login, refresh and logout.
type AuthService struct {
	users             store.UserRepository
	devices           store.DeviceRepository
	guard             store.AuthGuardRepository
	hasher            security.Hasher
	tokens            *security.TokenManager
	allowRegistration bool

	dummyOnce sync.Once
	dummyHash string
}

// NewAuthService wires the authentication use cases.
func NewAuthService(
	users store.UserRepository,
	devices store.DeviceRepository,
	guard store.AuthGuardRepository,
	hasher security.Hasher,
	tokens *security.TokenManager,
	allowRegistration bool,
) *AuthService {
	return &AuthService{
		users:             users,
		devices:           devices,
		guard:             guard,
		hasher:            hasher,
		tokens:            tokens,
		allowRegistration: allowRegistration,
	}
}

// Register creates an account and its first device. In line with
// docs/sync-protocol.md the register response carries only an access token.
func (s *AuthService) Register(ctx context.Context, email, password, deviceName, platform string) (Session, error) {
	if !s.allowRegistration {
		return Session{}, ErrRegistrationDisabled
	}
	email = normalizeEmail(email)
	if email == "" || password == "" {
		return Session{}, ErrInvalidInput
	}
	passwordHash, err := s.hasher.Hash(password)
	if err != nil {
		return Session{}, fmt.Errorf("hash password: %w", err)
	}
	user, err := s.users.CreateUser(ctx, email, passwordHash)
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			return Session{}, ErrEmailTaken
		}
		return Session{}, err
	}
	device, err := s.devices.CreateDevice(ctx, user.ID, deviceName, platform)
	if err != nil {
		return Session{}, err
	}
	pair, err := s.tokens.Issue(user.ID, device.ID, device.TokenVersion)
	if err != nil {
		return Session{}, err
	}
	return Session{User: user, Device: device, AccessToken: pair.AccessToken}, nil
}

// Login verifies the password, registers a device and issues both tokens.
func (s *AuthService) Login(ctx context.Context, email, password, deviceName, platform string) (Session, error) {
	email = normalizeEmail(email)
	if lockedUntil, err := s.guard.LoginLock(ctx, email); err == nil && !lockedUntil.IsZero() {
		return Session{}, ErrAccountLocked
	}
	user, err := s.users.UserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			s.verifyDummy(password)
			return Session{}, ErrInvalidCredentials
		}
		return Session{}, err
	}
	if !s.hasher.Verify(password, user.PasswordHash) {
		_, _, _ = s.guard.RecordLoginFailure(ctx, email)
		return Session{}, ErrInvalidCredentials
	}
	_ = s.guard.ClearLoginFailures(ctx, email)
	device, err := s.devices.CreateDevice(ctx, user.ID, deviceName, platform)
	if err != nil {
		return Session{}, err
	}
	pair, err := s.tokens.Issue(user.ID, device.ID, device.TokenVersion)
	if err != nil {
		return Session{}, err
	}
	return Session{
		User:         user,
		Device:       device,
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
	}, nil
}

// Refresh validates a refresh token and rotates the token pair. Tokens are
// stateless; revocation happens through the device record.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (Session, error) {
	claims, err := s.tokens.Parse(refreshToken, security.RefreshTokenType)
	if err != nil {
		return Session{}, ErrInvalidToken
	}
	device, err := s.devices.DeviceByID(ctx, claims.DeviceID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Session{}, ErrInvalidToken
		}
		return Session{}, err
	}
	if device.UserID != claims.UserID || device.Revoked {
		return Session{}, ErrInvalidToken
	}
	if claims.Version != device.TokenVersion {
		return Session{}, ErrInvalidToken
	}
	user, err := s.users.UserByID(ctx, claims.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return Session{}, ErrInvalidToken
		}
		return Session{}, err
	}
	nextVersion, rotated, err := s.devices.RotateTokenVersion(ctx, device.UserID, device.ID, device.TokenVersion)
	if err != nil {
		return Session{}, err
	}
	if !rotated {
		return Session{}, ErrInvalidToken
	}
	device.TokenVersion = nextVersion
	pair, err := s.tokens.Issue(user.ID, device.ID, nextVersion)
	if err != nil {
		return Session{}, err
	}
	return Session{
		User:         user,
		Device:       device,
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
	}, nil
}

// Logout revokes the calling device, which invalidates its tokens immediately.
func (s *AuthService) Logout(ctx context.Context, userID, deviceID uuid.UUID) error {
	return s.devices.RevokeDevice(ctx, userID, deviceID)
}

func (s *AuthService) verifyDummy(password string) {
	s.dummyOnce.Do(func() {
		hash, err := s.hasher.Hash("todo-flow-timing-equalizer")
		if err == nil {
			s.dummyHash = hash
		}
	})
	if s.dummyHash != "" {
		s.hasher.Verify(password, s.dummyHash)
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
