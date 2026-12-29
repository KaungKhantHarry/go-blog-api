package config

import (
	"strings"
	"testing"
)

const validSecret = "0123456789abcdef0123456789abcdef" // exactly 32 bytes

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		dbURL   string
		secret  string
		wantErr string // "" means success
	}{
		{"valid", "postgres://x", validSecret, ""},
		{"missing DATABASE_URL", "", validSecret, "DATABASE_URL is not set"},
		{"missing JWT_SECRET", "postgres://x", "", "JWT_SECRET is not set"},
		{"short JWT_SECRET", "postgres://x", validSecret[:31], "at least 32 bytes"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", tt.dbURL)
			t.Setenv("JWT_SECRET", tt.secret)

			cfg, err := Load()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if cfg.DatabaseURL != tt.dbURL || cfg.JWTSecret != tt.secret {
					t.Errorf("cfg = %+v", cfg)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want it to mention %q", err, tt.wantErr)
			}
		})
	}
}
