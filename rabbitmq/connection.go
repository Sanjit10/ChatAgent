package rabbitmq

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	amqp "github.com/rabbitmq/amqp091-go"
)

func NewConnection() (*amqp.Connection, error) {
	_ = godotenv.Load()

	connectionURL := os.Getenv(ConnectionURLEnv)
	if connectionURL == "" {
		return nil, fmt.Errorf("%s is not set", ConnectionURLEnv)
	}

	conn, err := amqp.Dial(connectionURL)
	if err != nil {
		return nil, err
	}

	if err := DeclareTopology(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return conn, nil
}
