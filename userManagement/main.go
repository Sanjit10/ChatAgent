package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"

	database "github.com/Sanjit10/ChatServer/sqlDB"
	userauth "github.com/Sanjit10/ChatServer/userManagement/userAuth"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func setupAPIs(db *sql.DB) (http.Handler, http.Handler) {
	dbQueries := database.New(db)
	authHandler := userauth.NewHandler(dbQueries)

	publicMux := http.NewServeMux()
	publicMux.HandleFunc("POST /api/signup", authHandler.SignUpHandler)
	publicMux.HandleFunc("POST /api/login", authHandler.LoginHandler)
	publicMux.HandleFunc("POST /api/refresh", authHandler.RefreshHandler)
	publicMux.HandleFunc("POST /api/revoke", authHandler.RevokeHandler)

	privateMux := http.NewServeMux()
	privateMux.HandleFunc("GET /health", handlerReadiness)

	return withCORS(publicMux), privateMux
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "https://localhost:8080")
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func handlerReadiness(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(http.StatusText(http.StatusOK)))
}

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

	// setupRoutes
	publicMux, privateMux := setupAPIs(db)

	// setup servers
	bctx := context.Background()
	runServers(publicMux, privateMux, bctx)
}
