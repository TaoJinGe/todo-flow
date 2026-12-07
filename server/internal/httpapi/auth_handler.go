package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/TaoJinGe/todo-flow/server/internal/service"
)

type userDTO struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type authResponse struct {
	AccessToken  string  `json:"accessToken"`
	RefreshToken string  `json:"refreshToken,omitempty"`
	User         userDTO `json:"user"`
	DeviceID     string  `json:"deviceId"`
}

type refreshResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}

type credentialsRequest struct {
	Email      string `json:"email"`
	Password   string `json:"password"`
	DeviceName string `json:"deviceName"`
	Platform   string `json:"platform"`
}

type refreshRequest struct {
	RefreshToken string `json:"refreshToken"`
}

// AuthHandler exposes /api/auth/*.
type AuthHandler struct {
	auth *service.AuthService
}

// NewAuthHandler creates the authentication handler.
func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

// Register implements POST /api/auth/register.
func (h *AuthHandler) Register(c *gin.Context) {
	var req credentialsRequest
	if err := decodeJSON(c, &req); err != nil {
		respondDecodeError(c, err)
		return
	}
	email, err := validateRegistration(req.Email, req.Password, req.DeviceName, req.Platform)
	if err != nil {
		respondValidation(c, err.Error())
		return
	}
	session, err := h.auth.Register(c.Request.Context(), email, req.Password, req.DeviceName, req.Platform)
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusCreated, authResponse{
		AccessToken: session.AccessToken,
		User:        userDTO{ID: session.User.ID.String(), Email: session.User.Email},
		DeviceID:    session.Device.ID.String(),
	})
}

// Login implements POST /api/auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req credentialsRequest
	if err := decodeJSON(c, &req); err != nil {
		respondDecodeError(c, err)
		return
	}
	email, err := validateLogin(req.Email, req.Password, req.DeviceName, req.Platform)
	if err != nil {
		respondValidation(c, err.Error())
		return
	}
	session, err := h.auth.Login(c.Request.Context(), email, req.Password, req.DeviceName, req.Platform)
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, authResponse{
		AccessToken:  session.AccessToken,
		RefreshToken: session.RefreshToken,
		User:         userDTO{ID: session.User.ID.String(), Email: session.User.Email},
		DeviceID:     session.Device.ID.String(),
	})
}

// Refresh implements POST /api/auth/refresh.
func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := decodeJSON(c, &req); err != nil {
		respondDecodeError(c, err)
		return
	}
	if strings.TrimSpace(req.RefreshToken) == "" {
		respondValidation(c, "refreshToken is required")
		return
	}
	session, err := h.auth.Refresh(c.Request.Context(), strings.TrimSpace(req.RefreshToken))
	if err != nil {
		writeAuthError(c, err)
		return
	}
	c.JSON(http.StatusOK, refreshResponse{AccessToken: session.AccessToken, RefreshToken: session.RefreshToken})
}

// Logout implements POST /api/auth/logout and revokes the calling device.
func (h *AuthHandler) Logout(c *gin.Context) {
	user, ok := CurrentUser(c)
	if !ok {
		unauthorized(c)
		return
	}
	device, ok := CurrentDevice(c)
	if !ok {
		unauthorized(c)
		return
	}
	if err := h.auth.Logout(c.Request.Context(), user.ID, device.ID); err != nil {
		writeAuthError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writeAuthError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrAccountLocked):
		respondError(c, http.StatusTooManyRequests, "account_locked", "too many failed logins; try again later")
	case errors.Is(err, service.ErrInvalidCredentials):
		respondError(c, http.StatusUnauthorized, "invalid_credentials", "email or password is incorrect")
	case errors.Is(err, service.ErrEmailTaken):
		respondError(c, http.StatusConflict, "email_taken", "email is already registered")
	case errors.Is(err, service.ErrRegistrationDisabled):
		respondError(c, http.StatusForbidden, "registration_disabled", "registration is disabled")
	case errors.Is(err, service.ErrInvalidToken):
		respondError(c, http.StatusUnauthorized, "invalid_token", "refresh token is invalid or revoked")
	default:
		internalError(c, err)
	}
}
