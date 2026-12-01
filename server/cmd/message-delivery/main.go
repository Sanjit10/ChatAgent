package main

import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/Sanjit10/ChatAgent/server/internal/services/delivery"
	deliverybroker "github.com/Sanjit10/ChatAgent/server/internal/services/delivery/broker"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/rabbitmq"
	"github.com/Sanjit10/ChatAgent/server/internal/shared/runtime"
	_ "github.com/lib/pq"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() (err error) {
	cfg, err := delivery.LoadConfig()
	if err != nil {
		return err
	}

	ctx, stop := runtime.SignalContext()
	defer stop()

	db, err := runtime.OpenPostgres(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()

	conn, err := rabbitmq.NewConnection(cfg.RabbitURL)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := conn.CloseDeadline(time.Now().Add(5 * time.Second)); !errors.Is(closeErr, amqp.ErrClosed) {
			err = errors.Join(err, closeErr)
		}
	}()

	worker, err := deliverybroker.NewWorker(conn, delivery.NewPostgresRepository(db))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, worker.Close()) }()

	return worker.Run(ctx)
}
