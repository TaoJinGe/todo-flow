package httpapi

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type accountResponse struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

// AccountHandler exposes the authenticated account endpoint.
type AccountHandler struct{}

// NewAccountHandler creates the account handler.
func NewAccountHandler() *AccountHandler {
	return &AccountHandler{}
}

// Me implements GET /api/me.
func (h *AccountHandler) Me(c *gin.Context) {
	user, ok := CurrentUser(c)
	if !ok {
		unauthorized(c)
		return
	}
	c.JSON(http.StatusOK, accountResponse{
		ID:        user.ID.String(),
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	})
}
