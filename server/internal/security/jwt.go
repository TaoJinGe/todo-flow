package security

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	// AccessTokenType is the JWT "typ" claim value for access tokens.
	AccessTokenType = "access"
	// RefreshTokenType is the JWT "typ" claim value for refresh tokens.
	RefreshTokenType = "refresh"

	// AccessTokenTTL is the access token lifetime required by the protocol.
	AccessTokenTTL = 15 * time.Minute
	// RefreshTokenTTL is the refresh token lifetime required by the protocol.
	RefreshTokenTTL = 30 * 24 * time.Hour

	// MinSecretLength is the minimum accepted JWT signing secret length.
	MinSecretLength = 32
)

// ErrInvalidToken is returned for any malformed, expired or mistyped token.
var ErrInvalidToken = errors.New("invalid token")

// Claims are the validated claims extracted from a token.
type Claims struct {
	UserID    uuid.UUID
	DeviceID  uuid.UUID
	Type      string
	Version   int
	ExpiresAt time.Time
	IssuedAt  time.Time
}

// TokenPair is an access/refresh token pair.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

// TokenParser is the read side of the token service used by middleware.
type TokenParser interface {
	Parse(token, wantType string) (Claims, error)
}

// TokenIssuer is the write side of the token service used by auth flows.
type TokenIssuer interface {
	Issue(userID, deviceID uuid.UUID) (TokenPair, error)
}

// TokenManager issues and validates HS256 JWTs.
type TokenManager struct {
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	now        func() time.Time
}

// Option customises a TokenManager (used for clock injection in tests).
type Option func(*TokenManager)

// WithClock replaces the time source; it is intended for tests.
func WithClock(now func() time.Time) Option {
	return func(m *TokenManager) {
		if now != nil {
			m.now = now
		}
	}
}

// NewTokenManager validates the secret and creates a token manager.
func NewTokenManager(secret string, accessTTL, refreshTTL time.Duration, opts ...Option) (*TokenManager, error) {
	if len(secret) < MinSecretLength {
		return nil, fmt.Errorf("jwt secret must be at least %d characters", MinSecretLength)
	}
	if accessTTL <= 0 || refreshTTL <= 0 {
		return nil, errors.New("token lifetimes must be positive")
	}
	m := &TokenManager{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
		now:        time.Now,
	}
	for _, opt := range opts {
		opt(m)
	}
	return m, nil
}

type jwtClaims struct {
	DeviceID      string `json:"did"`
	Type          string `json:"typ"`
	DeviceVersion int    `json:"ver"`
	jwt.RegisteredClaims
}

// Issue creates a new access/refresh token pair tied to a device token version.
func (m *TokenManager) Issue(userID, deviceID uuid.UUID, version int) (TokenPair, error) {
	now := m.now().UTC()
	access, err := m.sign(userID, deviceID, AccessTokenType, version, now, m.accessTTL)
	if err != nil {
		return TokenPair{}, err
	}
	refresh, err := m.sign(userID, deviceID, RefreshTokenType, version, now, m.refreshTTL)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}

func (m *TokenManager) sign(userID, deviceID uuid.UUID, typ string, version int, now time.Time, ttl time.Duration) (string, error) {
	claims := jwtClaims{
		DeviceID:      deviceID.String(),
		Type:          typ,
		DeviceVersion: version,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}

// Parse validates a token and requires it to carry the expected "typ" claim.
func (m *TokenManager) Parse(token, wantType string) (Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &jwtClaims{}, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithTimeFunc(m.now))
	if err != nil || !parsed.Valid {
		return Claims{}, ErrInvalidToken
	}
	claims, ok := parsed.Claims.(*jwtClaims)
	if !ok || claims.Type != wantType || claims.ExpiresAt == nil || claims.IssuedAt == nil {
		return Claims{}, ErrInvalidToken
	}
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	deviceID, err := uuid.Parse(claims.DeviceID)
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	return Claims{
		UserID:    userID,
		DeviceID:  deviceID,
		Type:      claims.Type,
		Version:   claims.DeviceVersion,
		ExpiresAt: claims.ExpiresAt.Time,
		IssuedAt:  claims.IssuedAt.Time,
	}, nil
}
