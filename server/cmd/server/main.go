// Command server runs the Todo Flow sync API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/TaoJinGe/todo-flow/server/internal/buildinfo"
	"github.com/TaoJinGe/todo-flow/server/internal/config"
	"github.com/TaoJinGe/todo-flow/server/internal/db"
	"github.com/TaoJinGe/todo-flow/server/internal/httpapi"
	"github.com/TaoJinGe/todo-flow/server/internal/security"
	"github.com/TaoJinGe/todo-flow/server/internal/service"
	"github.com/TaoJinGe/todo-flow/server/internal/store/postgres"
	"github.com/TaoJinGe/todo-flow/server/migrations"
)

const (
	shutdownTimeout   = 15 * time.Second
	loginRateLimit    = 10
	loginRateWindow   = time.Minute
	registerRateLimit = 5
	refreshRateLimit  = 30
)

func main() {
	if isHealthcheckRequest(os.Args[1:]) {
		os.Exit(runHealthcheck())
	}
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("configuration error: %w", err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	slog.SetDefault(logger)
	time.Local = cfg.Location
	logger.Info("starting todo-flow server",
		"version", buildinfo.String(),
		"port", cfg.Port,
		"timezone", cfg.Location.String(),
		"registration", cfg.AllowRegistration,
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if err := db.Migrate(ctx, pool, migrations.FS, logger); err != nil {
		return err
	}

	tokens, err := security.NewTokenManager(cfg.JWTSecret, security.AccessTokenTTL, security.RefreshTokenTTL)
	if err != nil {
		return fmt.Errorf("configure JWT: %w", err)
	}

	st := postgres.New(pool)
	authService := service.NewAuthService(st, st, security.NewArgon2Hasher(), tokens, cfg.AllowRegistration)
	syncService := service.NewSyncService(st)
	deviceService := service.NewDeviceService(st)

	router := httpapi.New(httpapi.Deps{
		Version:         buildinfo.String(),
		Auth:            authService,
		Sync:            syncService,
		Devices:         deviceService,
		Tokens:          tokens,
		Users:           st,
		DeviceRepo:      st,
		CORSOrigins:     cfg.CORSOrigins,
		TrustedProxies:  cfg.TrustedProxies,
		LoginLimiter:    security.NewIPLimiter(loginRateLimit, loginRateWindow),
		RegisterLimiter: security.NewIPLimiter(registerRateLimit, loginRateWindow),
		RefreshLimiter:  security.NewIPLimiter(refreshRateLimit, loginRateWindow),
		Logger:          logger,
	})

	server := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("listen and serve: %w", err)
	case <-ctx.Done():
		logger.Info("shutdown signal received, draining connections")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		logger.Info("server stopped")
		return nil
	}
}
