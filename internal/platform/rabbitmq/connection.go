package rabbitmq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

func NewConnection(connectionURL string) (*amqp.Connection, error) {
	if connectionURL == "" {
		return nil, fmt.Errorf("rabbitmq connection URL is empty")
	}

	conn, err := amqp.Dial(connectionURL)
	if err != nil {
		return nil, err
	}

	if err := DeclareStaticTopology(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return conn, nil
}
