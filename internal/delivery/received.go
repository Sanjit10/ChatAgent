package delivery

import (
	"context"
	"database/sql"

	"github.com/Sanjit10/ChatServer/internal/platform/rabbitmq"
	database "github.com/Sanjit10/ChatServer/internal/store"
	amqp "github.com/rabbitmq/amqp091-go"
)

func ProcessReceivedMsg(conn *amqp.Connection, db *sql.DB, ctx context.Context) error {
	queries := database.New(db)

	eventManager := &EventManager{
		database:      queries,
		eventHandlers: setupEventHandlers(),
		ctx:           ctx,
		amqpConn:      conn,
	}

	return rabbitmq.Subscribe(
		conn,
		rabbitmq.MessageDirectExchangeName,
		rabbitmq.MessageDirectQueueName,
		rabbitmq.MessageDirectBindingKey,
		rabbitmq.QueueTypeTransient,
		false,
		eventManager.eventRouteHandler,
	)
}
