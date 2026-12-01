// Package env provides shared environment-variable loading and parsing helpers.
package env

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const (
	DefaultTLSCertFile    = "./infra/secrets/server.crt"
	DefaultTLSKeyFile     = "./infra/secrets/server.key"
	DefaultAllowedOrigins = "https://localhost:5173,http://localhost:5173,https://localhost:4173,http://localhost:4173"
)

// LoadDotEnv loads a .env file from the working directory or parent directory
// without overriding already-set environment variables.
func LoadDotEnv() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")
}

func Required(keys ...string) (map[string]string, error) {
	values := make(map[string]string, len(keys))
	for _, key := range keys {
		value := os.Getenv(key)
		if value == "" {
			return nil, fmt.Errorf("required environment variable %s is not set", key)
		}
		values[key] = value
	}
	return values, nil
}

func OrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func ParseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}
