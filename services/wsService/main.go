package main

import (
	"context"
	"log"
	"net/http"
	"os"

	serviceexecutor "github.com/Sanjit10/ChatServer/services/wsService/serviceExecutor"
	"github.com/joho/godotenv"
)

func main() {
	// load env
	godotenv.Load()

	// Create a root ctx and a CancelFunc which can be used to cancel retentionMap goroutine
	rootCtx := context.Background()
	ctx, cancel := context.WithCancel(rootCtx)

	defer cancel()

	setupAPI(ctx)

	// Serve web socket
	err := http.ListenAndServeTLS(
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
func setupAPI(ctx context.Context) {

	// Create a Manager instance used to handle WebSocket Connections
	manager := serviceexecutor.NewManager(ctx)

	// Serve the ./frontend directory at Route /
	http.Handle("/", http.FileServer(http.Dir("./services/dummy_frontend")))
	http.HandleFunc("/login", manager.LoginHandler)
	http.HandleFunc("/ws", manager.ServeWS)
}
