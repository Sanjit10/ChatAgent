package main

import (
	"context"
	"database/sql"
	"log"
	"os"

	processmessage "github.com/Sanjit10/ChatServer/msgDelivery/processMessage"
	"github.com/Sanjit10/ChatServer/rabbitmq"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// load env
	godotenv.Load()

	// setup db engine
	dbURL := os.Getenv("MUSAK_DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Couldn't connect to db")
	}
	defer db.Close()

	// setup rabbitMQ
	conn, err := rabbitmq.NewConnection()
	if err != nil {
		log.Fatal("Couldn't connect to rabbitmq")
	}
	ctx := context.Background()
	err = processmessage.ProcessReceivedMsg(conn, db, ctx)
	if err != nil {
		log.Fatal("Couldn't proces received message")
	}
}
