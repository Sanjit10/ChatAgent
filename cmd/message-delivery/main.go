package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Sanjit10/ChatServer/internal/config"
	"github.com/Sanjit10/ChatServer/internal/delivery"
	"github.com/Sanjit10/ChatServer/internal/platform/rabbitmq"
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
	appConfig, err := config.LoadMessageDelivery()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	db, err := sql.Open("postgres", appConfig.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	readyCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = db.PingContext(readyCtx)
	cancel()
	if err != nil {
		return err
	}
	conn, err := rabbitmq.NewConnection(appConfig.RabbitURL)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := conn.CloseDeadline(time.Now().Add(5 * time.Second)); !errors.Is(closeErr, amqp.ErrClosed) {
			err = errors.Join(err, closeErr)
		}
	}()
	service, err := delivery.NewService(db, conn)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, service.Close()) }()
	return service.Run(ctx)
}
