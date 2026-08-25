package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/Sanjit10/ChatServer/internal/config"
	gateway "github.com/Sanjit10/ChatServer/internal/gateway"
	"github.com/Sanjit10/ChatServer/internal/platform/rabbitmq"
	database "github.com/Sanjit10/ChatServer/internal/store"
	_ "github.com/lib/pq"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	appConfig, err := config.LoadWebSocket()
	if err != nil {
		log.Fatal(err)
	}

	// setup DB
	db, err := sql.Open("postgres", appConfig.DatabaseURL)
	if err != nil {
		log.Fatal("Couldn't load the database.")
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

	setupAPI(db, conn, appConfig.JWTSecret, appConfig.WebRoot)

	// Serve web socket
	err = http.ListenAndServeTLS(
		appConfig.Addr,
		appConfig.TLSCertFile,
		appConfig.TLSKeyFile,
		nil,
	)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}

}

// setupAPI will start all Routes and their Handlers
func setupAPI(db *sql.DB, conn *amqp.Connection, jwtSecret, webRoot string) {
	// queries
	dbQueries := database.New(db)

	// Create a Manager instance used to handle WebSocket Connections
	manager := gateway.NewManager(dbQueries, jwtSecret, conn)

	// Serve the browser test client at Route /
	http.Handle("/", http.FileServer(http.Dir(webRoot)))
	http.HandleFunc("/ws", manager.ServeWS)
}
