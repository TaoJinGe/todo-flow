package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/TaoJinGe/todo-flow/server/internal/security"
)

// BodyLimit caps request bodies at 4 MiB.
func BodyLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
		}
		c.Next()
	}
}

// RateLimit applies the login limiter keyed by client IP.
func RateLimit(limiter *security.IPLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		if limiter == nil {
			c.Next()
			return
		}
		if !limiter.Allow(c.ClientIP()) {
			c.Header("Retry-After", "60")
			respondError(c, http.StatusTooManyRequests, "rate_limited", "too many login attempts; retry later")
			return
		}
		c.Next()
	}
}
