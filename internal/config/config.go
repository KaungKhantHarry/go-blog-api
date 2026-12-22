package config

import (
	"errors"
	"os"
)

// Config holds settings read from the environment.
type Config struct {
	DatabaseURL string
}

// Load reads configuration from environment variables.
// It returns an error if a required variable is empty.
func Load() (Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is not set")
	}
	return Config{DatabaseURL: dbURL}, nil
}
