package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/TaoJinGe/todo-flow/server/internal/security"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

// AuthMiddleware validates bearer tokens and loads the current user/device.
type AuthMiddleware struct {
	tokens  security.TokenParser
	users   store.UserRepository
	devices store.DeviceRepository
}

// NewAuthMiddleware wires the authentication middleware.
func NewAuthMiddleware(tokens security.TokenParser, users store.UserRepository, devices store.DeviceRepository) *AuthMiddleware {
	return &AuthMiddleware{tokens: tokens, users: users, devices: devices}
}

// Require rejects missing, malformed, expired or revoked credentials. The
// device is reloaded on every request so revocation takes effect immediately.
func (m *AuthMiddleware) Require() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			unauthorized(c)
			return
		}
		claims, err := m.tokens.Parse(token, security.AccessTokenType)
		if err != nil {
			unauthorized(c)
			return
		}
		device, err := m.devices.DeviceByID(c.Request.Context(), claims.DeviceID)
		if err != nil {
			if !errors.Is(err, store.ErrNotFound) {
				internalError(c, err)
				return
			}
			unauthorized(c)
			return
		}
		if device.UserID != claims.UserID || device.Revoked {
			unauthorized(c)
			return
		}
		user, err := m.users.UserByID(c.Request.Context(), claims.UserID)
		if err != nil {
			if !errors.Is(err, store.ErrNotFound) {
				internalError(c, err)
				return
			}
			unauthorized(c)
			return
		}
		setAuthContext(c, user, device)
		c.Next()
	}
}

func bearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false
	}
	return token, true
}

func unauthorized(c *gin.Context) {
	respondError(c, http.StatusUnauthorized, "unauthorized", "authentication required")
}

func internalError(c *gin.Context, err error) {
	requestLogger(c).Error("request failed", "error", err, "path", c.Request.URL.Path)
	respondError(c, http.StatusInternalServerError, "internal_error", "internal server error")
}
