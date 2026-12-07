package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/TaoJinGe/todo-flow/server/internal/security"
	"github.com/TaoJinGe/todo-flow/server/internal/service"
	"github.com/TaoJinGe/todo-flow/server/internal/store"
)

// Deps are the dependencies required to build the HTTP router.
type Deps struct {
	Version         string
	Auth            *service.AuthService
	Sync            *service.SyncService
	Devices         *service.DeviceService
	Tokens          security.TokenParser
	Users           store.UserRepository
	DeviceRepo      store.DeviceRepository
	CORSOrigins     []string
	TrustedProxies  []string
	LoginLimiter    *security.IPLimiter
	RegisterLimiter *security.IPLimiter
	RefreshLimiter  *security.IPLimiter
	Logger          *slog.Logger
}

// New builds the Gin router with all routes and middleware.
func New(deps Deps) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	if deps.Logger == nil {
		deps.Logger = slog.Default()
	}
	router := gin.New()
	if err := router.SetTrustedProxies(deps.TrustedProxies); err != nil {
		deps.Logger.Warn("invalid trusted proxies; client IPs will use the direct peer", "error", err)
		_ = router.SetTrustedProxies(nil)
	}
	router.Use(gin.Recovery())
	router.Use(RequestLogger(deps.Logger))
	router.Use(CORS(deps.CORSOrigins))
	router.Use(BodyLimit())

	authHandler := NewAuthHandler(deps.Auth)
	syncHandler := NewSyncHandler(deps.Sync)
	deviceHandler := NewDeviceHandler(deps.Devices)
	accountHandler := NewAccountHandler()
	healthHandler := NewHealthHandler(deps.Version)
	authMiddleware := NewAuthMiddleware(deps.Tokens, deps.Users, deps.DeviceRepo)

	api := router.Group("/api")
	api.GET("/health", healthHandler.Get)

	auth := api.Group("/auth")
	auth.POST("/register", RateLimit(deps.RegisterLimiter), authHandler.Register)
	auth.POST("/login", RateLimit(deps.LoginLimiter), authHandler.Login)
	auth.POST("/refresh", RateLimit(deps.RefreshLimiter), authHandler.Refresh)

	protected := api.Group("")
	protected.Use(authMiddleware.Require())
	protected.POST("/auth/logout", authHandler.Logout)
	protected.GET("/me", accountHandler.Me)
	protected.GET("/devices", deviceHandler.List)
	protected.DELETE("/devices/:id", deviceHandler.Delete)
	protected.POST("/sync/push", syncHandler.Push)
	protected.GET("/sync/pull", syncHandler.Pull)

	router.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, errorEnvelope{Error: errorDetail{Code: "not_found", Message: "route not found"}})
	})
	return router
}
