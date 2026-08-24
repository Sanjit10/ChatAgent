package main

import (
	"context"
	"database/sql"
	"log"
	"os/signal"
	"syscall"

	"github.com/Sanjit10/ChatServer/internal/config"
	delivery "github.com/Sanjit10/ChatServer/internal/delivery"
	"github.com/Sanjit10/ChatServer/internal/platform/rabbitmq"
	_ "github.com/lib/pq"
)

func main() {
	appConfig, err := config.LoadMessageDelivery()
	if err != nil {
		log.Fatal(err)
	}

	// setup db engine
	db, err := sql.Open("postgres", appConfig.DatabaseURL)
	if err != nil {
		log.Fatal("Couldn't connect to db")
	}
	defer func() {
		_ = db.Close()
	}()

	// setup rabbitMQ
	conn, err := rabbitmq.NewConnection(appConfig.RabbitURL)
	if err != nil {
		log.Fatalf("Couldn't connect to RabbitMQ: %v", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := delivery.ProcessReceivedMsg(conn, db, ctx); err != nil {
		log.Fatalf("Couldn't start message consumer: %v", err)
	}

	<-ctx.Done()
}
