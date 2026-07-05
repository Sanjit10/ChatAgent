package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	database "github.com/Sanjit10/ChatServer/sqlDB"
	serviceexecutor "github.com/Sanjit10/ChatServer/wsManagement/serviceExecutor"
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

	setupAPI(db)

	// Serve web socket
	err = http.ListenAndServeTLS(
		os.Getenv("WS_PORT"),
		"./secrets/server.crt",
		"./secrets/server.key",
		nil,
	)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}

}

// setupAPI will start all Routes and their Handlers
func setupAPI(db *sql.DB) {
	// queries
	dbQueries := database.New(db)

	// Create a Manager instance used to handle WebSocket Connections
	manager := serviceexecutor.NewManager(dbQueries, os.Getenv("JWT_SECRET"))

	// Serve the ./frontend directory at Route /
	http.Handle("/", http.FileServer(http.Dir("./testFrontEnd")))
	http.HandleFunc("/ws", manager.ServeWS)
}
