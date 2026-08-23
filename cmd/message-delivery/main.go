package main

import (
	"context"
	"database/sql"
	"log"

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
	defer db.Close()

	// setup rabbitMQ
	conn, err := rabbitmq.NewConnection(appConfig.RabbitURL)
	if err != nil {
		log.Fatal("Couldn't connect to rabbitmq")
	}
	defer conn.Close()

	ctx := context.Background()
	err = delivery.ProcessReceivedMsg(conn, db, ctx)
	if err != nil {
		log.Fatal("Couldn't proces received message")
	}
}
