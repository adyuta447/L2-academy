package config

import (
	"strings"
	"testing"
)

// clearEnv blanks every setting so a developer's shell or .env cannot leak into a test.
func clearEnv(t *testing.T) {
	t.Helper()

	for _, k := range []string{
		"APP_ENV", "PORT", "DATABASE_URL", "APP_URL", "JWT_SECRET", "COOKIE_SECURE",
		"TRUSTED_PROXIES", "UPLOAD_DIR", "APP_TIMEZONE", "SMTP_HOST", "SMTP_PORT",
		"SMTP_USERNAME", "SMTP_PASSWORD", "MAIL_FROM",
	} {
		t.Setenv(k, "")
	}
}

func TestLoadDevelopmentDefaults(t *testing.T) {
	clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.AllowedOrigin != "http://localhost:3000" {
		t.Errorf("AllowedOrigin = %q", cfg.AllowedOrigin)
	}
	if cfg.CookieSecure {
		t.Error("CookieSecure should default to false outside production")
	}
	if len(cfg.JWTSecret) < 32 {
		t.Errorf("dev JWT secret should be generated, got %d bytes", len(cfg.JWTSecret))
	}
	if cfg.Location.String() != "Asia/Jakarta" {
		t.Errorf("Location = %s", cfg.Location)
	}
	if got := strings.Join(cfg.TrustedProxies, ","); got != "127.0.0.1,::1" {
		t.Errorf("TrustedProxies = %s", got)
	}
}

func TestLoadProductionRules(t *testing.T) {
	good := map[string]string{
		"APP_ENV":    "production",
		"APP_URL":    "https://l2.example.com",
		"JWT_SECRET": strings.Repeat("s", 32),
		"SMTP_HOST":  "smtp.example.com",
	}

	tests := []struct {
		name    string
		mutate  map[string]string
		wantErr string // empty = valid
	}{
		{"all set", nil, ""},
		{"short secret", map[string]string{"JWT_SECRET": "short"}, "JWT_SECRET"},
		{"missing secret", map[string]string{"JWT_SECRET": ""}, "JWT_SECRET"},
		{"http app url", map[string]string{"APP_URL": "http://l2.example.com"}, "APP_URL"},
		{"insecure cookie", map[string]string{"COOKIE_SECURE": "false"}, "COOKIE_SECURE"},
		{"no smtp", map[string]string{"SMTP_HOST": ""}, "SMTP_HOST"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearEnv(t)
			for k, v := range good {
				t.Setenv(k, v)
			}
			for k, v := range tt.mutate {
				t.Setenv(k, v)
			}

			cfg, err := Load()

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Load() error = %v", err)
				}
				if !cfg.CookieSecure {
					t.Error("CookieSecure should default to true in production")
				}

				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Load() error = %v, want mention of %s", err, tt.wantErr)
			}
		})
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	tests := []struct{ key, value string }{
		{"APP_URL", "not-a-url"},
		{"APP_TIMEZONE", "Mars/Olympus"},
		{"TRUSTED_PROXIES", "127.0.0.1,banana"},
		{"COOKIE_SECURE", "maybe"},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			clearEnv(t)
			t.Setenv(tt.key, tt.value)

			if _, err := Load(); err == nil || !strings.Contains(err.Error(), tt.key) {
				t.Errorf("Load() error = %v, want mention of %s", err, tt.key)
			}
		})
	}
}
