package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/Sanjit10/ChatServer/database"
	serviceexecutor "github.com/Sanjit10/ChatServer/wsService/serviceExecutor"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func main() {
	// load env
	godotenv.Load()

	// setup DB
	dbURL := os.Getenv("MUSAK_DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Couldn't load the database.")
	}

	// Create a root ctx and a CancelFunc which can be used to cancel retentionMap goroutine
	rootCtx := context.Background()
	ctx, cancel := context.WithCancel(rootCtx)

	defer cancel()

	setupAPI(ctx, db)

	// Serve web socket
	err = http.ListenAndServeTLS(
		os.Getenv("WS_PORT"),
		"./services/wsService/secrets/server.crt",
		"./services/wsService/secrets/server.key",
		nil,
	)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}

}

// setupAPI will start all Routes and their Handlers
func setupAPI(ctx context.Context, db *sql.DB) {
	// queries
	dbQueries := database.New(db)

	// Create a Manager instance used to handle WebSocket Connections
	manager := serviceexecutor.NewManager(ctx, dbQueries)

	// Serve the ./frontend directory at Route /
	http.Handle("/", http.FileServer(http.Dir("./services/dummy_frontend")))
	http.HandleFunc("/login", manager.LoginHandler)
	http.HandleFunc("/ws", manager.ServeWS)
}
