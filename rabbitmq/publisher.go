package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

func PublishJSON[T any](ch *amqp.Channel, exchange, key string, val T) error {
	return PublishJSONWithContext(context.Background(), ch, exchange, key, val)
}

func PublishJSONWithContext[T any](
	ctx context.Context,
	ch *amqp.Channel,
	exchange,
	key string,
	val T,
) error {
	body, err := json.Marshal(val)
	if err != nil {
		return fmt.Errorf("marshal rabbitmq json message: %w", err)
	}

	message := amqp.Publishing{
		ContentType: "application/json",
		Body:        body,
	}

	if err := ch.PublishWithContext(ctx, exchange, key, false, false, message); err != nil {
		return fmt.Errorf("publish rabbitmq json message: %w", err)
	}

	return nil
}
