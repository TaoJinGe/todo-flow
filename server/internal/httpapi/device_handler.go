package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/TaoJinGe/todo-flow/server/internal/service"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

type deviceDTO struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Platform   string    `json:"platform"`
	CreatedAt  time.Time `json:"createdAt"`
	LastSeenAt time.Time `json:"lastSeenAt"`
	Revoked    bool      `json:"revoked"`
}

// DeviceHandler exposes /api/devices.
type DeviceHandler struct {
	devices *service.DeviceService
}

// NewDeviceHandler creates the device handler.
func NewDeviceHandler(devices *service.DeviceService) *DeviceHandler {
	return &DeviceHandler{devices: devices}
}

// List implements GET /api/devices.
func (h *DeviceHandler) List(c *gin.Context) {
	user, ok := CurrentUser(c)
	if !ok {
		unauthorized(c)
		return
	}
	devices, err := h.devices.List(c.Request.Context(), user.ID)
	if err != nil {
		internalError(c, err)
		return
	}
	out := make([]deviceDTO, 0, len(devices))
	for _, device := range devices {
		out = append(out, deviceDTO{
			ID:         device.ID.String(),
			Name:       device.Name,
			Platform:   device.Platform,
			CreatedAt:  device.CreatedAt,
			LastSeenAt: device.LastSeenAt,
			Revoked:    device.Revoked,
		})
	}
	c.JSON(http.StatusOK, gin.H{"devices": out})
}

// Delete implements DELETE /api/devices/{id} and revokes a device.
func (h *DeviceHandler) Delete(c *gin.Context) {
	user, ok := CurrentUser(c)
	if !ok {
		unauthorized(c)
		return
	}
	deviceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondValidation(c, "device id must be a UUID")
		return
	}
	if err := h.devices.Revoke(c.Request.Context(), user.ID, deviceID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			respondError(c, http.StatusNotFound, "not_found", "device not found")
			return
		}
		internalError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
