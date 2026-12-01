package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const (
	defaultTLSCertFile    = "./secrets/server.crt"
	defaultTLSKeyFile     = "./secrets/server.key"
	defaultAllowedOrigins = "https://localhost:5173,http://localhost:5173,https://localhost:4173,http://localhost:4173"
)

type UserManagement struct {
	DatabaseURL    string
	JWTSecret      string
	PublicAddr     string
	InternalAddr   string
	TLSCertFile    string
	TLSKeyFile     string
	AllowedOrigins []string
}

type WebSocket struct {
	DatabaseURL    string
	RabbitURL      string
	JWTSecret      string
	Addr           string
	TLSCertFile    string
	TLSKeyFile     string
	AllowedOrigins []string
}

type MessageDelivery struct {
	DatabaseURL string
	RabbitURL   string
}

func LoadUserManagement() (UserManagement, error) {
	loadDotEnv()

	values, err := required("MUSAK_DB_URL", "JWT_SECRET", "EXTERNAL_USR_MGMT_PROT", "INTERNAL_USR_MGMT_PROT")
	if err != nil {
		return UserManagement{}, err
	}

	return UserManagement{
		DatabaseURL:    values["MUSAK_DB_URL"],
		JWTSecret:      values["JWT_SECRET"],
		PublicAddr:     values["EXTERNAL_USR_MGMT_PROT"],
		InternalAddr:   values["INTERNAL_USR_MGMT_PROT"],
		TLSCertFile:    valueOrDefault("TLS_CERT_FILE", defaultTLSCertFile),
		TLSKeyFile:     valueOrDefault("TLS_KEY_FILE", defaultTLSKeyFile),
		AllowedOrigins: parseCSV(valueOrDefault("ALLOWED_ORIGINS", defaultAllowedOrigins)),
	}, nil
}

func LoadWebSocket() (WebSocket, error) {
	loadDotEnv()

	values, err := required("MUSAK_DB_URL", "RABBITMQ_CON_URL", "JWT_SECRET", "WS_PORT")
	if err != nil {
		return WebSocket{}, err
	}

	return WebSocket{
		DatabaseURL:    values["MUSAK_DB_URL"],
		RabbitURL:      values["RABBITMQ_CON_URL"],
		JWTSecret:      values["JWT_SECRET"],
		Addr:           values["WS_PORT"],
		TLSCertFile:    valueOrDefault("TLS_CERT_FILE", defaultTLSCertFile),
		TLSKeyFile:     valueOrDefault("TLS_KEY_FILE", defaultTLSKeyFile),
		AllowedOrigins: parseCSV(valueOrDefault("ALLOWED_ORIGINS", defaultAllowedOrigins)),
	}, nil
}

func LoadMessageDelivery() (MessageDelivery, error) {
	loadDotEnv()

	values, err := required("MUSAK_DB_URL", "RABBITMQ_CON_URL")
	if err != nil {
		return MessageDelivery{}, err
	}

	return MessageDelivery{
		DatabaseURL: values["MUSAK_DB_URL"],
		RabbitURL:   values["RABBITMQ_CON_URL"],
	}, nil
}

func loadDotEnv() {
	_ = godotenv.Load()
}

func required(keys ...string) (map[string]string, error) {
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

func valueOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func parseCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			values = append(values, trimmed)
		}
	}
	return values
}
