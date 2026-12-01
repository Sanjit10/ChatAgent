// Package gateway manages WebSocket client sessions, room subscriptions, and live message delivery.
package gateway

import "github.com/Sanjit10/ChatAgent/server/internal/shared/env"

type Config struct {
	RabbitURL      string
	JWTSecret      string
	PublicAddr     string
	InternalAddr   string
	TLSCertFile    string
	TLSKeyFile     string
	AllowedOrigins []string
}

func LoadConfig() (Config, error) {
	env.LoadDotEnv()

	values, err := env.Required("RABBITMQ_URL", "JWT_SECRET", "WS_PUBLIC_ADDR")
	if err != nil {
		return Config{}, err
	}

	return Config{
		RabbitURL:      values["RABBITMQ_URL"],
		JWTSecret:      values["JWT_SECRET"],
		PublicAddr:     values["WS_PUBLIC_ADDR"],
		InternalAddr:   env.OrDefault("WS_INTERNAL_ADDR", ""),
		TLSCertFile:    env.OrDefault("TLS_CERT_FILE", env.DefaultTLSCertFile),
		TLSKeyFile:     env.OrDefault("TLS_KEY_FILE", env.DefaultTLSKeyFile),
		AllowedOrigins: env.ParseCSV(env.OrDefault("ALLOWED_ORIGINS", env.DefaultAllowedOrigins)),
	}, nil
}
