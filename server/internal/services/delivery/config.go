package delivery

import "github.com/Sanjit10/ChatAgent/server/internal/shared/env"

type Config struct {
	DatabaseURL string
	RabbitURL   string
}

func LoadConfig() (Config, error) {
	env.LoadDotEnv()

	values, err := env.Required("DATABASE_URL", "RABBITMQ_URL")
	if err != nil {
		return Config{}, err
	}

	return Config{
		DatabaseURL: values["DATABASE_URL"],
		RabbitURL:   values["RABBITMQ_URL"],
	}, nil
}
