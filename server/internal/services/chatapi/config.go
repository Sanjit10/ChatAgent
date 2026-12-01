// Package chatapi composes the HTTP API service for auth, channels, and history.
package chatapi

import "github.com/Sanjit10/ChatAgent/server/internal/shared/env"

type Config struct {
	DatabaseURL    string
	JWTSecret      string
	PublicAddr     string
	InternalAddr   string
	TLSCertFile    string
	TLSKeyFile     string
	AllowedOrigins []string
}

func LoadConfig() (Config, error) {
	env.LoadDotEnv()

	values, err := env.Required("DATABASE_URL", "JWT_SECRET", "API_PUBLIC_ADDR", "API_INTERNAL_ADDR")
	if err != nil {
		return Config{}, err
	}

	return Config{
		DatabaseURL:    values["DATABASE_URL"],
		JWTSecret:      values["JWT_SECRET"],
		PublicAddr:     values["API_PUBLIC_ADDR"],
		InternalAddr:   values["API_INTERNAL_ADDR"],
		TLSCertFile:    env.OrDefault("TLS_CERT_FILE", env.DefaultTLSCertFile),
		TLSKeyFile:     env.OrDefault("TLS_KEY_FILE", env.DefaultTLSKeyFile),
		AllowedOrigins: env.ParseCSV(env.OrDefault("ALLOWED_ORIGINS", env.DefaultAllowedOrigins)),
	}, nil
}
