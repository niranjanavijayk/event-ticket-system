// Package config reads settings from environment variables.
package config

import (
	"os"
	"strconv"
)

// Config holds runtime settings.
type Config struct {
	Port               string
	DatabaseURL        string
	TimeZone           string
	APIKey             string
	RateLimitPerMinute int
	AutoMigrate        bool
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Load returns the configuration with local-development defaults.
func Load() Config {
	limit, err := strconv.Atoi(env("RATE_LIMIT_PER_MINUTE", "300"))
	if err != nil {
		limit = 300
	}
	return Config{
		Port:               env("PORT", "8080"),
		DatabaseURL:        env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/event_booking?sslmode=disable"),
		TimeZone:           env("APP_TIMEZONE", "Asia/Kolkata"),
		APIKey:             os.Getenv("API_KEY"),
		RateLimitPerMinute: limit,
		AutoMigrate:        env("AUTO_MIGRATE", "true") == "true",
	}
}
