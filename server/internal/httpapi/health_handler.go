package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthHandler serves the unauthenticated liveness endpoint.
type HealthHandler struct {
	version string
}

// NewHealthHandler creates the handler reported by GET /api/health.
func NewHealthHandler(version string) *HealthHandler {
	if version == "" {
		version = "dev"
	}
	return &HealthHandler{version: version}
}

// Get returns {"status":"ok","version":"..."} exactly as specified.
func (h *HealthHandler) Get(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "version": h.version})
}
