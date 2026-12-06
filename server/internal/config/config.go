// Package config loads and validates the server configuration from environment
// variables. Missing required values fail fast at startup.
package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // embed the IANA database for containers without tzdata
)

// Defaults for optional settings.
const (
	DefaultPort              = 8080
	DefaultLogLevel          = "info"
	DefaultAllowRegistration = true
	DefaultTZ                = "UTC"
)

// Config is the validated runtime configuration.
type Config struct {
	DatabaseURL       string
	JWTSecret         string
	Port              int
	LogLevel          slog.Level
	AllowRegistration bool
	CORSOrigins       []string
	TrustedProxies    []string
	Location          *time.Location
}

// Addr returns the listen address for net/http.
func (c Config) Addr() string {
	return fmt.Sprintf(":%d", c.Port)
}

// Load reads the process environment and validates it.
func Load() (Config, error) {
	return FromEnv(os.LookupEnv)
}

// FromEnv builds a Config using getenv, which makes the loader testable.
func FromEnv(getenv func(string) (string, bool)) (Config, error) {
	get := func(key string) string {
		value, _ := getenv(key)
		return strings.TrimSpace(value)
	}

	cfg := Config{}

	cfg.DatabaseURL = get("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required (PostgreSQL connection string)")
	}

	cfg.JWTSecret = get("JWT_SECRET")
	if cfg.JWTSecret == "" {
		return Config{}, fmt.Errorf("JWT_SECRET is required and must be at least 32 characters")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, fmt.Errorf("JWT_SECRET must be at least 32 characters (got %d)", len(cfg.JWTSecret))
	}

	port := DefaultPort
	if raw := get("PORT"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 65535 {
			return Config{}, fmt.Errorf("PORT must be an integer between 1 and 65535")
		}
		port = parsed
	}
	cfg.Port = port

	level, err := parseLogLevel(get("LOG_LEVEL"))
	if err != nil {
		return Config{}, err
	}
	cfg.LogLevel = level

	allowRegistration := DefaultAllowRegistration
	if raw := get("ALLOW_REGISTRATION"); raw != "" {
		parsed, err := strconv.ParseBool(strings.ToLower(raw))
		if err != nil {
			return Config{}, fmt.Errorf("ALLOW_REGISTRATION must be true or false")
		}
		allowRegistration = parsed
	}
	cfg.AllowRegistration = allowRegistration

	origins, err := parseOrigins(get("CORS_ORIGINS"))
	if err != nil {
		return Config{}, err
	}
	cfg.CORSOrigins = origins

	proxies, err := parseProxies(get("TRUSTED_PROXIES"))
	if err != nil {
		return Config{}, err
	}
	cfg.TrustedProxies = proxies

	tz := get("TZ")
	if tz == "" {
		tz = DefaultTZ
	}
	location, err := time.LoadLocation(tz)
	if err != nil {
		return Config{}, fmt.Errorf("TZ must be a valid IANA time zone (got %q)", tz)
	}
	cfg.Location = location

	return cfg, nil
}

func parseLogLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(raw) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error")
	}
}

func parseOrigins(raw string) ([]string, error) {
	if raw == "" {
		return nil, nil
	}
	var origins []string
	for _, item := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(item)
		if origin == "" {
			continue
		}
		if origin == "*" {
			return nil, fmt.Errorf("CORS_ORIGINS must list explicit origins; wildcard is not allowed")
		}
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return nil, fmt.Errorf("CORS_ORIGINS contains an invalid origin %q", origin)
		}
		if (parsed.Path != "" && parsed.Path != "/") || parsed.RawQuery != "" || parsed.Fragment != "" {
			return nil, fmt.Errorf("CORS_ORIGINS must contain origins without path/query/fragment (got %q)", origin)
		}
		origins = append(origins, strings.TrimRight(origin, "/"))
	}
	return origins, nil
}

func parseProxies(raw string) ([]string, error) {
	if raw == "" {
		return []string{"127.0.0.1", "::1"}, nil
	}
	var proxies []string
	for _, item := range strings.Split(raw, ",") {
		proxy := strings.TrimSpace(item)
		if proxy == "" {
			continue
		}
		if proxy == "*" {
			return nil, fmt.Errorf("TRUSTED_PROXIES must list explicit IPs/CIDRs; wildcard is not allowed")
		}
		if net.ParseIP(proxy) == nil {
			if _, _, err := net.ParseCIDR(proxy); err != nil {
				return nil, fmt.Errorf("TRUSTED_PROXIES contains an invalid IP/CIDR %q", proxy)
			}
		}
		proxies = append(proxies, proxy)
	}
	return proxies, nil
}
