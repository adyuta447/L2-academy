// Package config reads the API settings from the environment (and an optional .env file).
package config

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // the container image has no zoneinfo; APP_TIMEZONE must still resolve
)

const minJWTSecretBytes = 32

// Config holds every setting the API needs.
type Config struct {
	AppEnv         string
	Port           string
	DatabaseURL    string
	AppURL         string
	AllowedOrigin  string // scheme://host of AppURL, compared with the Origin header
	JWTSecret      string
	CookieSecure   bool
	TrustedProxies []string
	UploadDir      string
	Location       *time.Location // APP_TIMEZONE: streak days and admin datetime-local input

	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	MailFrom     string
}

// IsProduction reports whether the API runs in production (Gin release mode).
func (c Config) IsProduction() bool {
	return c.AppEnv == "production"
}

// Load reads .env (when present) and then the process environment, which wins.
// In production it refuses weak or missing security settings.
func Load() (Config, error) {
	loadDotEnv(".env")

	cfg := Config{
		AppEnv:       env("APP_ENV", "local"),
		Port:         env("PORT", "8080"),
		DatabaseURL:  env("DATABASE_URL", "postgres://l2:l2secret@localhost:5432/l2_academy?sslmode=disable"),
		AppURL:       env("APP_URL", "http://localhost:3000"),
		JWTSecret:    env("JWT_SECRET", ""),
		UploadDir:    env("UPLOAD_DIR", "./storage/uploads"),
		SMTPHost:     env("SMTP_HOST", ""),
		SMTPPort:     env("SMTP_PORT", "587"),
		SMTPUsername: env("SMTP_USERNAME", ""),
		SMTPPassword: env("SMTP_PASSWORD", ""),
		MailFrom:     env("MAIL_FROM", "L2 Academy <no-reply@l2-academy.test>"),
	}

	var errs []error

	origin, err := originOf(cfg.AppURL)
	if err != nil {
		errs = append(errs, err)
	}
	cfg.AllowedOrigin = origin

	cfg.CookieSecure, err = strconv.ParseBool(env("COOKIE_SECURE", strconv.FormatBool(cfg.IsProduction())))
	if err != nil {
		errs = append(errs, fmt.Errorf("COOKIE_SECURE: %w", err))
	}

	cfg.TrustedProxies, err = parseProxies(env("TRUSTED_PROXIES", "127.0.0.1,::1"))
	if err != nil {
		errs = append(errs, err)
	}

	cfg.Location, err = time.LoadLocation(env("APP_TIMEZONE", "Asia/Jakarta"))
	if err != nil {
		errs = append(errs, fmt.Errorf("APP_TIMEZONE: %w", err))
	}

	if cfg.IsProduction() {
		errs = append(errs, cfg.productionErrors()...)
	} else if cfg.JWTSecret == "" {
		cfg.JWTSecret = randomSecret()
		slog.Warn("JWT_SECRET is empty: using a random secret, sessions will not survive a restart")
	}

	return cfg, errors.Join(errs...)
}

func (c Config) productionErrors() []error {
	var errs []error

	if len(c.JWTSecret) < minJWTSecretBytes {
		errs = append(errs, fmt.Errorf("JWT_SECRET must be at least %d bytes in production", minJWTSecretBytes))
	}
	if !strings.HasPrefix(c.AppURL, "https://") {
		errs = append(errs, errors.New("APP_URL must start with https:// in production"))
	}
	if !c.CookieSecure {
		errs = append(errs, errors.New("COOKIE_SECURE must be true in production"))
	}
	if c.SMTPHost == "" {
		errs = append(errs, errors.New("SMTP_HOST is required in production"))
	}

	return errs
}

func randomSecret() string {
	b := make([]byte, minJWTSecretBytes)
	_, _ = rand.Read(b) // never fails on supported platforms (Go 1.24+)

	return hex.EncodeToString(b)
}

func originOf(rawURL string) (string, error) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("APP_URL %q must be an absolute URL such as http://localhost:3000", rawURL)
	}

	return u.Scheme + "://" + u.Host, nil
}

// parseProxies validates every entry so gin.SetTrustedProxies cannot fail later.
func parseProxies(list string) ([]string, error) {
	var proxies []string

	for p := range strings.SplitSeq(list, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, err := netip.ParsePrefix(p); err != nil {
			if _, err := netip.ParseAddr(p); err != nil {
				return nil, fmt.Errorf("TRUSTED_PROXIES: %q is not an IP or CIDR", p)
			}
		}
		proxies = append(proxies, p)
	}

	return proxies, nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}

	return fallback
}

// loadDotEnv sets KEY=VALUE lines from path without overriding variables already set.
func loadDotEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}

	if err := scanner.Err(); err != nil {
		slog.Warn("reading dotenv file", "path", path, "error", err)
	}
}
