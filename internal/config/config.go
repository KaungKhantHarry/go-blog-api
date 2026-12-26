package config

import (
	"errors"
	"os"
)

// minJWTSecretBytes keeps the HS256 signing key at least as long as its hash output.
const minJWTSecretBytes = 32

// Config holds settings read from the environment.
type Config struct {
	DatabaseURL string
	JWTSecret   string
}

// Load reads configuration from environment variables.
// It returns an error if a required variable is empty or too weak.
func Load() (Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return Config{}, errors.New("config: DATABASE_URL is not set")
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return Config{}, errors.New("config: JWT_SECRET is not set")
	}
	if len(secret) < minJWTSecretBytes {
		return Config{}, errors.New("config: JWT_SECRET must be at least 32 bytes")
	}

	return Config{DatabaseURL: dbURL, JWTSecret: secret}, nil
}
