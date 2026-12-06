package config

import (
	"strings"
	"testing"
)

func lookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}

func validEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL": "postgres://todo-flow:secret@localhost:5432/todo-flow?sslmode=disable",
		"JWT_SECRET":   strings.Repeat("s", 32),
	}
}

func TestFromEnvDefaults(t *testing.T) {
	cfg, err := FromEnv(lookup(validEnv()))
	if err != nil {
		t.Fatalf("FromEnv() error = %v", err)
	}
	if cfg.Port != DefaultPort {
		t.Fatalf("Port = %d, want %d", cfg.Port, DefaultPort)
	}
	if !cfg.AllowRegistration {
		t.Fatal("AllowRegistration should default to true")
	}
	if cfg.Location.String() != "UTC" {
		t.Fatalf("Location = %q, want UTC", cfg.Location.String())
	}
	if len(cfg.CORSOrigins) != 0 {
		t.Fatalf("CORSOrigins = %v, want empty", cfg.CORSOrigins)
	}
	if got := cfg.Addr(); got != ":8080" {
		t.Fatalf("Addr() = %q, want :8080", got)
	}
}

func TestFromEnvOverrides(t *testing.T) {
	env := validEnv()
	env["PORT"] = "9090"
	env["LOG_LEVEL"] = "debug"
	env["ALLOW_REGISTRATION"] = "FALSE"
	env["CORS_ORIGINS"] = "http://localhost:5173, https://app.example.com/"
	env["TZ"] = "Asia/Shanghai"

	cfg, err := FromEnv(lookup(env))
	if err != nil {
		t.Fatalf("FromEnv() error = %v", err)
	}
	if cfg.Port != 9090 {
		t.Fatalf("Port = %d, want 9090", cfg.Port)
	}
	if cfg.LogLevel.String() != "DEBUG" {
		t.Fatalf("LogLevel = %v, want DEBUG", cfg.LogLevel)
	}
	if cfg.AllowRegistration {
		t.Fatal("AllowRegistration should be false")
	}
	if len(cfg.CORSOrigins) != 2 || cfg.CORSOrigins[1] != "https://app.example.com" {
		t.Fatalf("CORSOrigins = %v", cfg.CORSOrigins)
	}
	if cfg.Location.String() != "Asia/Shanghai" {
		t.Fatalf("Location = %q, want Asia/Shanghai", cfg.Location.String())
	}
}

func TestFromEnvMissingRequired(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(map[string]string)
		wantErr string
	}{
		{
			name:    "missing database url",
			mutate:  func(env map[string]string) { delete(env, "DATABASE_URL") },
			wantErr: "DATABASE_URL",
		},
		{
			name:    "missing jwt secret",
			mutate:  func(env map[string]string) { delete(env, "JWT_SECRET") },
			wantErr: "JWT_SECRET",
		},
		{
			name:    "short jwt secret",
			mutate:  func(env map[string]string) { env["JWT_SECRET"] = "1234567890" },
			wantErr: "at least 32",
		},
		{
			name:    "invalid port",
			mutate:  func(env map[string]string) { env["PORT"] = "99999" },
			wantErr: "PORT",
		},
		{
			name:    "invalid log level",
			mutate:  func(env map[string]string) { env["LOG_LEVEL"] = "verbose" },
			wantErr: "LOG_LEVEL",
		},
		{
			name:    "invalid registration flag",
			mutate:  func(env map[string]string) { env["ALLOW_REGISTRATION"] = "maybe" },
			wantErr: "ALLOW_REGISTRATION",
		},
		{
			name:    "wildcard cors",
			mutate:  func(env map[string]string) { env["CORS_ORIGINS"] = "*" },
			wantErr: "wildcard",
		},
		{
			name:    "invalid cors origin",
			mutate:  func(env map[string]string) { env["CORS_ORIGINS"] = "localhost:5173" },
			wantErr: "invalid origin",
		},
		{
			name:    "cors origin with path",
			mutate:  func(env map[string]string) { env["CORS_ORIGINS"] = "https://app.example.com/path" },
			wantErr: "without path",
		},
		{
			name:    "invalid trusted proxy",
			mutate:  func(env map[string]string) { env["TRUSTED_PROXIES"] = "not-an-ip" },
			wantErr: "TRUSTED_PROXIES",
		},
		{
			name:    "invalid timezone",
			mutate:  func(env map[string]string) { env["TZ"] = "Mars/Olympus" },
			wantErr: "TZ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := validEnv()
			tt.mutate(env)
			_, err := FromEnv(lookup(env))
			if err == nil {
				t.Fatal("FromEnv() succeeded, want error")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %q, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}
