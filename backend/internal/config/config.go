// Package config reads the API settings from the environment (and an optional .env file).
package config

import (
	"bufio"
	"log"
	"os"
	"strings"
)

// Config holds every setting the API needs.
type Config struct {
	AppEnv      string
	Port        string
	DatabaseURL string
}

// IsProduction reports whether the API runs in production (Gin release mode).
func (c Config) IsProduction() bool {
	return c.AppEnv == "production"
}

// Load reads .env (when present) and then the process environment, which wins.
func Load() Config {
	loadDotEnv(".env")

	return Config{
		AppEnv:      env("APP_ENV", "local"),
		Port:        env("PORT", "8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://l2:l2secret@localhost:5432/l2_academy?sslmode=disable"),
	}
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
		log.Printf("reading %s: %v", path, err)
	}
}
