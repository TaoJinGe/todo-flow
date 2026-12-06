package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/TaoJinGe/todo-flow/server/internal/model"
)

const (
	userContextKey   = "todoflow.auth.user"
	deviceContextKey = "todoflow.auth.device"
)

func setAuthContext(c *gin.Context, user model.User, device model.Device) {
	c.Set(userContextKey, user)
	c.Set(deviceContextKey, device)
}

// CurrentUser returns the authenticated user populated by the auth middleware.
func CurrentUser(c *gin.Context) (model.User, bool) {
	value, exists := c.Get(userContextKey)
	if !exists {
		return model.User{}, false
	}
	user, ok := value.(model.User)
	return user, ok
}

// CurrentDevice returns the authenticated device.
func CurrentDevice(c *gin.Context) (model.Device, bool) {
	value, exists := c.Get(deviceContextKey)
	if !exists {
		return model.Device{}, false
	}
	device, ok := value.(model.Device)
	return device, ok
}
